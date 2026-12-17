package store

import (
	"database/sql"
	"errors"
	"fmt"

	"e-commerce/internal/ids"
	"e-commerce/internal/model"
)

// Erreurs du domaine panier, testées par les handlers avec errors.Is.
// ErrProductNotFound, lui, vient de products.go : il est commun aux produits.
var (
	ErrCartItemNotFound = errors.New("produit absent du panier")
	ErrInvalidQuantity  = errors.New("la quantité doit être au moins 1")
	ErrProductInactive  = errors.New("produit indisponible")
)

// ensureCart renvoie l'id et la référence du panier du client. S'il n'en a pas
// encore, il le crée : un client a toujours un panier, avec une référence BSK-.
// tx vient de l'appelant : tout se fait dans la même transaction.
func ensureCart(tx *sql.Tx, userID int64) (int64, string, error) {
	var (
		id        int64
		reference string
	)
	err := tx.QueryRow(`SELECT id, reference FROM carts WHERE user_id = ?`, userID).Scan(&id, &reference)
	if err == nil {
		return id, reference, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, "", fmt.Errorf("lecture du panier : %w", err)
	}

	reference, err = ids.New(ids.Basket)
	if err != nil {
		return 0, "", err
	}
	res, err := tx.Exec(`INSERT INTO carts (reference, user_id) VALUES (?, ?)`, reference, userID)
	if err != nil {
		return 0, "", fmt.Errorf("création du panier : %w", err)
	}
	id, err = res.LastInsertId()
	if err != nil {
		return 0, "", fmt.Errorf("création du panier : %w", err)
	}
	return id, reference, nil
}

// cartIDByUser renvoie l'id du panier du client sans le créer : ok vaut false
// s'il n'en a pas encore.
func cartIDByUser(tx *sql.Tx, userID int64) (id int64, ok bool, err error) {
	err = tx.QueryRow(`SELECT id FROM carts WHERE user_id = ?`, userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("lecture du panier : %w", err)
	}
	return id, true, nil
}

// productIDByReference renvoie l'id SQL du produit. Une référence inconnue
// donne ErrProductNotFound, comme partout ailleurs.
func productIDByReference(tx *sql.Tx, reference string) (int64, error) {
	var id int64
	err := tx.QueryRow(`SELECT id FROM products WHERE reference = ?`, reference).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrProductNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("lecture du produit %s : %w", reference, err)
	}
	return id, nil
}

// productIDDisponible renvoie l'id du produit qu'on veut ajouter au panier.
// Un produit que l'admin a désindexé (active = 0) renvoie ErrProductInactive.
func productIDDisponible(tx *sql.Tx, reference string) (int64, error) {
	var (
		id     int64
		active int
	)
	err := tx.QueryRow(`SELECT id, active FROM products WHERE reference = ?`, reference).Scan(&id, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrProductNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("lecture du produit %s : %w", reference, err)
	}
	if active == 0 { // un produit désindexé n'entre pas dans un panier
		return 0, ErrProductInactive
	}
	return id, nil
}

// CartByUser renvoie le panier du client, avec le prix TTC actuel de chaque
// produit. Un client sans panier en reçoit un vide : la ligne carts est créée
// au passage. Items est toujours une slice (vide et pas nil) pour le JSON.
func (s *Store) CartByUser(userID int64) (model.Cart, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return model.Cart{}, fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback() // sans effet après un Commit réussi

	cartID, reference, err := ensureCart(tx, userID)
	if err != nil {
		return model.Cart{}, err
	}

	rows, err := tx.Query(`
		SELECT p.reference, p.name, p.price_ht, p.tva_bp, ci.quantity, p.active
		FROM cart_items ci
		JOIN products p ON p.id = ci.product_id
		WHERE ci.cart_id = ?
		ORDER BY p.name COLLATE NOCASE`, cartID)
	if err != nil {
		return model.Cart{}, fmt.Errorf("lecture du panier : %w", err)
	}
	defer rows.Close()

	cart := model.Cart{ID: reference, Items: []model.CartItem{}}
	for rows.Next() {
		var (
			item    model.CartItem
			priceHT int64
			tvaBP   int64
			active  int
		)
		err := rows.Scan(&item.ProductID, &item.Name, &priceHT, &tvaBP, &item.Quantity, &active)
		if err != nil {
			return model.Cart{}, fmt.Errorf("lecture d'une ligne du panier : %w", err)
		}
		item.UnitPriceTTC = model.PriceTTC(priceHT, tvaBP) // le prix courant du catalogue
		item.Available = active != 0                       // false si l'admin a désindexé le produit
		cart.Items = append(cart.Items, item)
	}
	if err := rows.Err(); err != nil {
		return model.Cart{}, fmt.Errorf("parcours du panier : %w", err)
	}
	rows.Close() // libère la requête avant le Commit

	if err := tx.Commit(); err != nil {
		return model.Cart{}, fmt.Errorf("validation du panier : %w", err)
	}
	return cart, nil
}

// AddCartItem ajoute quantity exemplaires du produit reference au panier du
// client. Si le produit y figure déjà, les quantités s'additionnent.
func (s *Store) AddCartItem(userID int64, reference string, quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback()

	productID, err := productIDDisponible(tx, reference)
	if err != nil {
		return err
	}

	cartID, _, err := ensureCart(tx, userID)
	if err != nil {
		return err
	}

	var current int
	err = tx.QueryRow(`SELECT quantity FROM cart_items WHERE cart_id = ? AND product_id = ?`,
		cartID, productID).Scan(&current)
	switch {
	case errors.Is(err, sql.ErrNoRows): // première fois : on insère la ligne
		_, err = tx.Exec(`INSERT INTO cart_items (cart_id, product_id, quantity) VALUES (?, ?, ?)`,
			cartID, productID, quantity)
	case err != nil:
		return fmt.Errorf("lecture de la ligne de panier : %w", err)
	default: // déjà dans le panier : on additionne
		_, err = tx.Exec(`UPDATE cart_items SET quantity = ? WHERE cart_id = ? AND product_id = ?`,
			current+quantity, cartID, productID)
	}
	if err != nil {
		return fmt.Errorf("ajout au panier : %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation de l'ajout au panier : %w", err)
	}
	return nil
}

// SetCartItemQuantity remplace la quantité d'un produit qui est déjà dans le
// panier. Un produit absent du panier donne ErrCartItemNotFound.
func (s *Store) SetCartItemQuantity(userID int64, reference string, quantity int) error {
	if quantity <= 0 {
		return ErrInvalidQuantity
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback()

	cartID, ok, err := cartIDByUser(tx, userID)
	if err != nil {
		return err
	}
	if !ok { // pas encore de panier : aucune ligne à modifier
		return ErrCartItemNotFound
	}
	productID, err := productIDByReference(tx, reference)
	if err != nil {
		return err
	}

	res, err := tx.Exec(`UPDATE cart_items SET quantity = ? WHERE cart_id = ? AND product_id = ?`,
		quantity, cartID, productID)
	if err != nil {
		return fmt.Errorf("modification de la ligne de panier : %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("modification de la ligne de panier : %w", err)
	}
	if n == 0 {
		return ErrCartItemNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation de la modification du panier : %w", err)
	}
	return nil
}

// RemoveCartItem retire un produit du panier. Un produit absent du panier
// donne ErrCartItemNotFound ; une référence inconnue donne ErrProductNotFound.
func (s *Store) RemoveCartItem(userID int64, reference string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback()

	cartID, ok, err := cartIDByUser(tx, userID)
	if err != nil {
		return err
	}
	productID, err := productIDByReference(tx, reference)
	if err != nil {
		return err
	}
	if !ok { // le produit existe, mais le client n'a pas de panier
		return ErrCartItemNotFound
	}

	res, err := tx.Exec(`DELETE FROM cart_items WHERE cart_id = ? AND product_id = ?`,
		cartID, productID)
	if err != nil {
		return fmt.Errorf("retrait du panier : %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("retrait du panier : %w", err)
	}
	if n == 0 {
		return ErrCartItemNotFound
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation du retrait du panier : %w", err)
	}
	return nil
}
