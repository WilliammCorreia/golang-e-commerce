package store

import (
	"errors"
	"fmt"

	"e-commerce/internal/password"
)

var ErrAlreadySeeded = errors.New("la base contient déjà des données")

func (s *Store) Seed() error {
	var users int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users); err != nil {
		return fmt.Errorf("comptage des utilisateurs : %w", err)
	}
	if users > 0 {
		return ErrAlreadySeeded
	}

	passwords := map[string]string{
		"admin@boutique.fr":   "AdminBoutique2026!",
		"alice@example.com":   "AliceBoutique2026!",
		"bruno@example.com":   "BrunoBoutique2026!",
		"charlie@example.com": "CharlieBoutique2026!",
	}
	hashes := make(map[string]string, len(passwords))
	for email, plain := range passwords {
		hash, err := password.Hash(plain)
		if err != nil {
			return fmt.Errorf("hachage du mot de passe de %s : %w", email, err)
		}
		hashes[email] = hash
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback() // sans effet après un Commit réussi

	write := func(query string, args ...any) (int64, error) {
		res, err := tx.Exec(query, args...)
		if err != nil {
			return 0, fmt.Errorf("écriture de démonstration (%s) : %w", query, err)
		}
		return res.LastInsertId()
	}

	userIDs := make(map[string]int64)
	for _, u := range []struct {
		email       string
		isAdmin     int
		confirmed   int
		confirmCode any
	}{
		{"admin@boutique.fr", 1, 1, nil},
		{"alice@example.com", 0, 1, nil},
		{"bruno@example.com", 0, 1, nil},
		{"charlie@example.com", 0, 0, "ABC123"},
	} {
		id, err := write(
			`INSERT INTO users (email, password_hash, is_admin, confirmed, confirm_code) VALUES (?, ?, ?, ?, ?)`,
			u.email, hashes[u.email], u.isAdmin, u.confirmed, u.confirmCode,
		)
		if err != nil {
			return err
		}
		userIDs[u.email] = id
	}

	productIDs := make(map[string]int64)
	for _, p := range []struct {
		reference   string
		name        string
		description string
		category    string
		priceHT     int64
		tvaBP       int64
	}{
		{"PDT-CLAVIE", "Clavier mécanique", "Clavier compact à switches rouges, disposition AZERTY.", "informatique", 5999, 2000},
		{"PDT-SOURIS", "Souris sans fil", "Souris ergonomique 2,4 GHz, autonomie de 6 mois.", "informatique", 2999, 2000},
		{"PDT-ECRAN1", "Écran 27 pouces QHD", "Écran IPS 2560 × 1440, 165 Hz, pied réglable.", "informatique", 24999, 2000},
		{"PDT-CASQUE", "Casque Bluetooth", "Casque nomade à réduction de bruit active.", "audio", 7999, 2000},
		{"PDT-THE001", "Thé vert bio 100 g", "Thé vert sencha issu de l'agriculture biologique.", "alimentation", 450, 550},
		{"PDT-CAHIER", "Cahier A5 ligné", "Cahier 96 pages, papier 90 g/m², couverture rigide.", "papeterie", 349, 550},
	} {
		id, err := write(
			`INSERT INTO products (reference, name, description, category, price_ht, tva_bp) VALUES (?, ?, ?, ?, ?, ?)`,
			p.reference, p.name, p.description, p.category, p.priceHT, p.tvaBP,
		)
		if err != nil {
			return err
		}
		productIDs[p.reference] = id
	}

	aliceCartID, err := write(
		`INSERT INTO carts (reference, user_id) VALUES (?, ?)`,
		"BSK-ALICE1", userIDs["alice@example.com"],
	)
	if err != nil {
		return err
	}
	brunoCartID, err := write(
		`INSERT INTO carts (reference, user_id) VALUES (?, ?)`,
		"BSK-BRUNO1", userIDs["bruno@example.com"],
	)
	if err != nil {
		return err
	}

	for _, item := range []struct {
		cartID    int64
		productID int64
		quantity  int64
	}{
		{brunoCartID, productIDs["PDT-ECRAN1"], 1},
		{brunoCartID, productIDs["PDT-CASQUE"], 1},
	} {
		if _, err := write(
			`INSERT INTO cart_items (cart_id, product_id, quantity) VALUES (?, ?, ?)`,
			item.cartID, item.productID, item.quantity,
		); err != nil {
			return err
		}
	}

	paidOrderID, err := write(
		`INSERT INTO orders (reference, user_id, status, cart_id) VALUES (?, ?, 'paid', ?)`,
		"CMD-ALICE1", userIDs["alice@example.com"], aliceCartID,
	)
	if err != nil {
		return err
	}

	cancelledOrderID, err := write(
		`INSERT INTO orders (reference, user_id, status, cart_id, cancel_reason) VALUES (?, ?, 'cancelled', ?, ?)`,
		"CMD-ALICE2", userIDs["alice@example.com"], nil, "Rupture de stock",
	)
	if err != nil {
		return err
	}

	pendingOrderID, err := write(
		`INSERT INTO orders (reference, user_id, status) VALUES (?, ?, 'pending')`,
		"CMD-BRUNO1", userIDs["bruno@example.com"],
	)
	if err != nil {
		return err
	}

	for _, item := range []struct {
		orderID      int64
		productID    int64
		quantity     int64
		unitPriceTTC int64
	}{
		{paidOrderID, productIDs["PDT-CLAVIE"], 1, 7199},
		{paidOrderID, productIDs["PDT-SOURIS"], 2, 3599},
		{cancelledOrderID, productIDs["PDT-CASQUE"], 1, 9599},
		{pendingOrderID, productIDs["PDT-THE001"], 2, 475},
		{pendingOrderID, productIDs["PDT-CAHIER"], 1, 368},
	} {
		if _, err := write(
			`INSERT INTO order_items (order_id, product_id, quantity, unit_price_ttc) VALUES (?, ?, ?, ?)`,
			item.orderID, item.productID, item.quantity, item.unitPriceTTC,
		); err != nil {
			return err
		}
	}

	paymentID, err := write(
		`INSERT INTO payments (order_id, cart_id, card_last4, card_exp, amount) VALUES (?, ?, ?, ?, ?)`,
		paidOrderID, aliceCartID, "4242", "12/30", 14397,
	)
	if err != nil {
		return err
	}
	if _, err := write(`UPDATE orders SET payment_id = ? WHERE id = ?`, paymentID, paidOrderID); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("validation de la transaction : %w", err)
	}
	return nil
}
