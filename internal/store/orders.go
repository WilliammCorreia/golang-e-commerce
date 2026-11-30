package store

import (
	"errors"
	"fmt"
	"time"

	"e-commerce/internal/model"
)

// ErrOrderNotFound indique qu'aucune commande ne correspond. Le handler le
// teste avec errors.Is pour répondre 404.
var ErrOrderNotFound = errors.New("commande introuvable")

// orderSelect est le début commun de toutes les lectures de commandes.
//   - JOIN users : pour afficher l'email du client plutôt que son numéro.
//   - LEFT JOIN payments : une commande créée par un admin n'a pas de paiement ;
//     avec LEFT JOIN, elle apparaît quand même (les colonnes de p valent NULL).
//   - COALESCE(colonne, valeur) remplace NULL par la valeur, ici une chaîne
//     vide : un string Go ne peut pas recevoir NULL, Scan renverrait une erreur.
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
// La commande d'un autre client donne ErrOrderNotFound, comme une référence
// inconnue : on ne révèle pas qu'elle existe.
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

// ListAllOrders renvoie toutes les commandes, pour l'administration.
func (s *Store) ListAllOrders() ([]model.Order, error) {
	return s.queryOrders(orderSelect + ` ORDER BY o.id DESC`)
}

// GetOrder renvoie n'importe quelle commande, pour l'administration.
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

// queryOrders exécute une requête qui commence par orderSelect, puis charge
// les lignes de chaque commande. args ...any est une fonction variadique :
// elle accepte 0, 1 ou plusieurs valeurs pour les « ? » de la requête.
func (s *Store) queryOrders(query string, args ...any) ([]model.Order, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("lecture des commandes : %w", err)
	}
	defer rows.Close()

	orders := []model.Order{} // liste vide et non nil : le JSON sera [] et pas null
	var dbIDs []int64         // id SQL de chaque commande, pour charger ses lignes
	for rows.Next() {
		var o model.Order
		var dbID int64
		var createdAt string // SQLite stocke la date en texte : "2026-11-29 18:05:27"
		err := rows.Scan(&dbID, &o.ID, &o.UserEmail, &o.Status, &o.CancelReason, &o.CardLast4, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("lecture d'une commande : %w", err)
		}
		o.CreatedAt, err = time.Parse(time.DateTime, createdAt) // time.DateTime = "2006-01-02 15:04:05"
		if err != nil {
			return nil, fmt.Errorf("date de la commande %s : %w", o.ID, err)
		}
		orders = append(orders, o)
		dbIDs = append(dbIDs, dbID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("parcours des commandes : %w", err)
	}

	// On ferme rows AVANT les requêtes suivantes : la base n'a qu'une connexion
	// (SetMaxOpenConns(1) dans store.go). Tant que rows est ouvert, il l'occupe,
	// et la requête suivante attendrait pour toujours. Le defer reste là au cas
	// où on sortirait plus tôt ; fermer deux fois ne pose pas de problème.
	rows.Close()

	for i := range orders { // i seul : on modifie orders[i], pas une copie
		orders[i].Items, err = s.orderItems(dbIDs[i])
		if err != nil {
			return nil, err
		}
	}
	return orders, nil
}

// orderItems renvoie les lignes d'une commande. Le nom et la référence viennent
// de products ; le prix vient de order_items, où il a été figé à l'achat.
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
