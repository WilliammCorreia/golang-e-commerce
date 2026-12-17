package store

import (
	"database/sql"
	"errors"
	"fmt"

	"e-commerce/internal/model"
)

// Erreurs du domaine produits, testées par les handlers avec errors.Is.
var (
	ErrProductNotFound       = errors.New("produit introuvable")
	ErrProductReferenceTaken = errors.New("référence produit déjà utilisée")
)

// productColumns est la liste des colonnes lues par scanProduct, dans l'ordre.
const productColumns = `reference, name, description, category, price_ht, tva_bp, active`

// boolToInt convertit un booléen en entier SQLite (0 ou 1), pour la colonne active.
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// scanProduct lit une ligne de products. Les colonnes doivent suivre l'ordre
// de productColumns. On lit active dans un int, puis on le convertit en booléen.
func scanProduct(scan func(dest ...any) error) (model.Product, error) {
	var (
		p      model.Product
		active int
	)
	if err := scan(&p.ID, &p.Name, &p.Description, &p.Category, &p.PriceHT, &p.TVABP, &active); err != nil {
		return model.Product{}, err
	}
	p.Active = active != 0
	return p, nil
}

// CreateProduct ajoute un produit. La référence PDT- est générée par l'API,
// pas ici.
func (s *Store) CreateProduct(p model.Product) error {
	_, err := s.db.Exec(
		`INSERT INTO products (reference, name, description, category, price_ht, tva_bp, active)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.Description, p.Category, p.PriceHT, p.TVABP, boolToInt(p.Active),
	)
	if isUniqueViolation(err) {
		return ErrProductReferenceTaken
	}
	if err != nil {
		return fmt.Errorf("création du produit %s : %w", p.ID, err)
	}
	return nil
}

// ListProducts renvoie les produits, les actifs d'abord puis triés par nom.
// Si includeInactive est faux, seuls les produits actifs sont renvoyés
// (catalogue et recherche).
func (s *Store) ListProducts(includeInactive bool) ([]model.Product, error) {
	query := `SELECT ` + productColumns + ` FROM products`
	if !includeInactive {
		query += ` WHERE active = 1`
	}
	query += ` ORDER BY active DESC, name COLLATE NOCASE`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("liste des produits : %w", err)
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		p, err := scanProduct(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("lecture d'un produit : %w", err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("parcours des produits : %w", err)
	}
	return products, nil
}

// GetProduct renvoie le produit qui porte la référence donnée, actif ou non.
func (s *Store) GetProduct(reference string) (model.Product, error) {
	row := s.db.QueryRow(
		`SELECT `+productColumns+` FROM products WHERE reference = ?`, reference,
	)
	p, err := scanProduct(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, ErrProductNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("lecture du produit %s : %w", reference, err)
	}
	return p, nil
}

// UpdateProduct enregistre les champs modifiables d'un produit existant, y
// compris son état actif. La référence n'est pas modifiable.
func (s *Store) UpdateProduct(p model.Product) error {
	res, err := s.db.Exec(
		`UPDATE products
		 SET name = ?, description = ?, category = ?, price_ht = ?, tva_bp = ?, active = ?
		 WHERE reference = ?`,
		p.Name, p.Description, p.Category, p.PriceHT, p.TVABP, boolToInt(p.Active), p.ID,
	)
	if err != nil {
		return fmt.Errorf("modification du produit %s : %w", p.ID, err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("modification du produit %s : %w", p.ID, err)
	}
	// SQLite peut renvoyer 0 quand les valeurs sont identiques : on vérifie
	// alors que le produit existe vraiment avant de répondre « introuvable ».
	if n == 0 {
		if _, err := s.GetProduct(p.ID); err != nil {
			return err
		}
	}
	return nil
}

// DeleteProduct supprime définitivement un produit qui n'est référencé ni par
// une commande ni par un panier. Sinon, il le désindexe (active = 0) pour
// préserver l'historique des commandes et les paniers en cours : la clé
// étrangère de order_items et cart_items interdirait la suppression.
// Le booléen renvoyé vaut true dans ce second cas.
func (s *Store) DeleteProduct(reference string) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, fmt.Errorf("début de la transaction : %w", err)
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRow(`SELECT id FROM products WHERE reference = ?`, reference).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, ErrProductNotFound
	}
	if err != nil {
		return false, fmt.Errorf("recherche du produit %s : %w", reference, err)
	}

	var sold, inCart int
	err = tx.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM order_items WHERE product_id = ?),
		        EXISTS(SELECT 1 FROM cart_items  WHERE product_id = ?)`,
		id, id,
	).Scan(&sold, &inCart)
	if err != nil {
		return false, fmt.Errorf("vérification des références du produit %s : %w", reference, err)
	}

	query := `DELETE FROM products WHERE id = ?`
	if sold != 0 || inCart != 0 { // déjà commandé ou dans un panier : on désindexe
		query = `UPDATE products SET active = 0 WHERE id = ?`
	}
	if _, err := tx.Exec(query, id); err != nil {
		return false, fmt.Errorf("suppression du produit %s : %w", reference, err)
	}
	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("validation de la transaction : %w", err)
	}
	return sold != 0 || inCart != 0, nil
}
