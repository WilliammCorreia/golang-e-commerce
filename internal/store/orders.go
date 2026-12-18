package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"e-commerce/internal/ids"
	"e-commerce/internal/model"
)

// Erreurs du domaine commandes, testées par les handlers avec errors.Is.
var (
	ErrOrderNotFound        = errors.New("commande introuvable")
	ErrCartEmpty            = errors.New("le panier est vide")
	ErrInvalidStatus        = errors.New("statut de commande inconnu")
	ErrCancelReasonRequired = errors.New("une raison est obligatoire pour annuler")
)

// orderSelect est le début de toutes les lectures de commandes. LEFT JOIN garde les
// commandes sans paiement, et COALESCE change NULL en texte vide pour Scan.
const orderSelect = `
SELECT o.id, o.reference, u.email, o.status,
       COALESCE(o.cancel_reason, ''), COALESCE(p.card_last4, ''), o.created_at
FROM orders o
JOIN users u ON u.id = o.user_id
LEFT JOIN payments p ON p.order_id = o.id`

// ListOrdersByUser renvoie les commandes d'un client, la plus récente d'abord.
func (s *Store) ListOrdersByUser(userID int64) ([]model.Order, error) {
	return s.queryOrders(orderSelect+` WHERE o.user_id = ? ORDER BY o.id DESC`, userID)
}

// GetOrderForUser renvoie une commande seulement si elle appartient au client.
// Sinon c'est ErrOrderNotFound, pour ne pas révéler qu'elle existe.
func (s *Store) GetOrderForUser(reference string, userID int64) (model.Order, error) {
	orders, err := s.queryOrders(orderSelect+` WHERE o.reference = ? AND o.user_id = ?`, reference, userID)
	if err != nil {
		return model.Order{}, err
	}
	if len(orders) == 0 {
		return model.Order{}, ErrOrderNotFound
	}
	return orders[0], nil
}

// ListAllOrders renvoie toutes les commandes, pour l'admin.
func (s *Store) ListAllOrders() ([]model.Order, error) {
	return s.queryOrders(orderSelect + ` ORDER BY o.id DESC`)
}

// GetOrder renvoie n'importe quelle commande, pour l'admin.
func (s *Store) GetOrder(reference string) (model.Order, error) {
	orders, err := s.queryOrders(orderSelect+` WHERE o.reference = ?`, reference)
	if err != nil {
		return model.Order{}, err
	}
	if len(orders) == 0 {
		return model.Order{}, ErrOrderNotFound
	}
	return orders[0], nil
}

// queryOrders lance une requête basée sur orderSelect, puis charge les lignes
// de chaque commande. args ...any accepte autant de valeurs qu'il y a de "?".
func (s *Store) queryOrders(query string, args ...any) ([]model.Order, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("lecture des commandes : %w", err)
	}
	defer rows.Close()

	orders := []model.Order{} // vide et pas nil, pour avoir [] en JSON
	var dbIDs []int64         // id SQL de chaque commande, pour lire ses lignes
	for rows.Next() {
		var o model.Order
		var dbID int64
		var createdAt string // SQLite garde la date en texte
		err := rows.Scan(&dbID, &o.ID, &o.UserEmail, &o.Status, &o.CancelReason, &o.CardLast4, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("lecture d'une commande : %w", err)
		}
		o.CreatedAt, err = time.Parse(time.DateTime, createdAt)
		if err != nil {
			return nil, fmt.Errorf("date de la commande %s : %w", o.ID, err)
		}
		orders = append(orders, o)
		dbIDs = append(dbIDs, dbID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("parcours des commandes : %w", err)
	}

	// La base n'a qu'une connexion : on libère rows avant la requête suivante,
	// sinon elle attendrait pour toujours.
	rows.Close()

	for i := range orders { // par l'index, pour modifier la vraie commande
		orders[i].Items, err = s.orderItems(dbIDs[i])
		if err != nil {
			return nil, err
		}
	}
	return orders, nil
}

// orderItems renvoie les lignes d'une commande. Le nom vient de products,
// le prix vient de order_items, où il a été figé à l'achat.
func (s *Store) orderItems(orderID int64) ([]model.OrderItem, error) {
	rows, err := s.db.Query(`
		SELECT p.reference, p.name, oi.unit_price_ttc, oi.quantity
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = ?
		ORDER BY oi.id`, orderID)
	if err != nil {
		return nil, fmt.Errorf("lecture des lignes de commande : %w", err)
	}
	defer rows.Close()

	items := []model.OrderItem{}
	for rows.Next() {
		var it model.OrderItem
		if err := rows.Scan(&it.ProductID, &it.Name, &it.UnitPriceTTC, &it.Quantity); err != nil {
			return nil, fmt.Errorf("lecture d'une ligne de commande : %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("parcours des lignes de commande : %w", err)
	}
	return items, nil
}

// cartLine est une ligne du panier au moment du paiement.
type cartLine struct {
	productID    int64
	quantity     int64
	unitPriceTTC int64
}

// PayCart transforme le panier du client en commande payée et vide le panier.
// La carte a déjà été vérifiée par l'API : on ne reçoit que ses 4 derniers chiffres.
func (s *Store) PayCart(userID int64, cardLast4, cardExpiry string) (model.Order, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.Order{}, fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback() // annule tout si on sort avant le Commit

	// Même petite fonction que dans le seed de Vincent : un Exec qui renvoie l'id créé.
	write := func(query string, args ...any) (int64, error) {
		res, err := tx.Exec(query, args...)
		if err != nil {
			return 0, fmt.Errorf("paiement : %w", err)
		}
		return res.LastInsertId()
	}

	cartID, lines, err := readCart(tx, userID)
	if err != nil {
		return model.Order{}, err
	}
	if len(lines) == 0 {
		return model.Order{}, ErrCartEmpty
	}

	var amount int64
	for _, l := range lines {
		amount += l.unitPriceTTC * l.quantity
	}

	reference, err := ids.New(ids.Order)
	if err != nil {
		return model.Order{}, err
	}
	orderID, err := write(`INSERT INTO orders (reference, user_id, status, cart_id) VALUES (?, ?, ?, ?)`,
		reference, userID, model.StatusPaid, cartID)
	if err != nil {
		return model.Order{}, err
	}
	for _, l := range lines {
		_, err := write(`INSERT INTO order_items (order_id, product_id, quantity, unit_price_ttc) VALUES (?, ?, ?, ?)`,
			orderID, l.productID, l.quantity, l.unitPriceTTC)
		if err != nil {
			return model.Order{}, err
		}
	}
	paymentID, err := write(`INSERT INTO payments (order_id, cart_id, card_last4, card_exp, amount) VALUES (?, ?, ?, ?, ?)`,
		orderID, cartID, cardLast4, cardExpiry, amount)
	if err != nil {
		return model.Order{}, err
	}
	if _, err := write(`UPDATE orders SET payment_id = ? WHERE id = ?`, paymentID, orderID); err != nil {
		return model.Order{}, err
	}
	if _, err := write(`DELETE FROM cart_items WHERE cart_id = ?`, cartID); err != nil {
		return model.Order{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.Order{}, fmt.Errorf("validation du paiement : %w", err)
	}
	return s.GetOrder(reference)
}

// readCart lit le panier du client avec le prix TTC actuel de chaque produit.
// Un produit désindexé par l'admin bloque le paiement avec ErrProductInactive.
func readCart(tx *sql.Tx, userID int64) (int64, []cartLine, error) {
	rows, err := tx.Query(`
		SELECT c.id, ci.product_id, ci.quantity, p.price_ht, p.tva_bp, p.active
		FROM carts c
		JOIN cart_items ci ON ci.cart_id = c.id
		JOIN products p ON p.id = ci.product_id
		WHERE c.user_id = ?`, userID)
	if err != nil {
		return 0, nil, fmt.Errorf("lecture du panier : %w", err)
	}
	defer rows.Close()

	var cartID int64
	var lines []cartLine
	for rows.Next() {
		var l cartLine
		var priceHT, tvaBP int64
		var active bool
		if err := rows.Scan(&cartID, &l.productID, &l.quantity, &priceHT, &tvaBP, &active); err != nil {
			return 0, nil, fmt.Errorf("lecture d'une ligne du panier : %w", err)
		}
		if !active {
			return 0, nil, ErrProductInactive
		}
		l.unitPriceTTC = model.PriceTTC(priceHT, tvaBP) // le prix est figé ici
		lines = append(lines, l)
	}
	if err := rows.Err(); err != nil {
		return 0, nil, fmt.Errorf("parcours du panier : %w", err)
	}
	return cartID, lines, nil
}

// UpdateOrderStatus change le statut d'une commande, pour l'admin.
// Annuler demande une raison ; les autres statuts effacent l'ancienne raison.
func (s *Store) UpdateOrderStatus(reference string, status model.OrderStatus, reason string) error {
	if !status.Valid() {
		return ErrInvalidStatus
	}
	var cancelReason any // nil devient NULL en base, comme confirm_code dans le seed
	if status == model.StatusCancelled {
		if strings.TrimSpace(reason) == "" {
			return ErrCancelReasonRequired
		}
		cancelReason = reason
	}

	res, err := s.db.Exec(`UPDATE orders SET status = ?, cancel_reason = ? WHERE reference = ?`,
		status, cancelReason, reference)
	if err != nil {
		return fmt.Errorf("changement de statut : %w", err)
	}
	n, err := res.RowsAffected() // même méthode que ConfirmUser de William
	if err != nil {
		return fmt.Errorf("changement de statut : %w", err)
	}
	if n == 0 {
		return ErrOrderNotFound
	}
	return nil
}

// CreateOrderForUser crée une commande en attente pour un client, choisie par l'admin.
// Un même produit saisi deux fois devient une seule ligne avec les quantités additionnées.
func (s *Store) CreateOrderForUser(email string, items []model.CartItemRequest) (model.Order, error) {
	if len(items) == 0 {
		return model.Order{}, ErrCartEmpty
	}

	tx, err := s.db.Begin()
	if err != nil {
		return model.Order{}, fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback()

	var userID int64
	err = tx.QueryRow(`SELECT id FROM users WHERE email = ?`, strings.TrimSpace(email)).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Order{}, ErrUserNotFound
	}
	if err != nil {
		return model.Order{}, fmt.Errorf("recherche du client : %w", err)
	}

	quantities := map[string]int{} // référence du produit vers quantité totale
	var references []string        // garde l'ordre de saisie
	for _, it := range items {
		if it.Quantity < 1 {
			return model.Order{}, ErrInvalidQuantity
		}
		ref := strings.ToUpper(strings.TrimSpace(it.ProductID))
		if _, deja := quantities[ref]; !deja {
			references = append(references, ref)
		}
		quantities[ref] += it.Quantity
	}

	reference, err := ids.New(ids.Order)
	if err != nil {
		return model.Order{}, err
	}
	res, err := tx.Exec(`INSERT INTO orders (reference, user_id, status) VALUES (?, ?, ?)`,
		reference, userID, model.StatusPending)
	if err != nil {
		return model.Order{}, fmt.Errorf("création de la commande : %w", err)
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		return model.Order{}, fmt.Errorf("création de la commande : %w", err)
	}

	for _, ref := range references {
		var productID, priceHT, tvaBP int64
		var active bool
		err := tx.QueryRow(`SELECT id, price_ht, tva_bp, active FROM products WHERE reference = ?`, ref).
			Scan(&productID, &priceHT, &tvaBP, &active)
		if errors.Is(err, sql.ErrNoRows) {
			return model.Order{}, fmt.Errorf("%w : %s", ErrProductNotFound, ref)
		}
		if err != nil {
			return model.Order{}, fmt.Errorf("lecture du produit %s : %w", ref, err)
		}
		if !active {
			return model.Order{}, fmt.Errorf("%w : %s", ErrProductInactive, ref)
		}
		_, err = tx.Exec(`INSERT INTO order_items (order_id, product_id, quantity, unit_price_ttc) VALUES (?, ?, ?, ?)`,
			orderID, productID, quantities[ref], model.PriceTTC(priceHT, tvaBP))
		if err != nil {
			return model.Order{}, fmt.Errorf("ajout du produit %s : %w", ref, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Order{}, fmt.Errorf("validation de la commande : %w", err)
	}
	return s.GetOrder(reference)
}
