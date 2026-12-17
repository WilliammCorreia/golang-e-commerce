package store

import (
	"fmt"

	"e-commerce/internal/model"
)

// SearchProducts renvoie les produits actifs du catalogue qui répondent à tous
// les critères du filtre (voir model.ProductFilter.Match), triés par nom. Un
// produit désindexé par l'admin n'est jamais renvoyé : la recherche ne sert
// qu'au catalogue.
//
// Le filtrage est fait en Go avec Match plutôt qu'en SQL : LIKE et LOWER dans
// SQLite ne gèrent les majuscules que pour l'ASCII (É et é ne se
// correspondent pas), et la règle reste ainsi une fonction pure, testable.
func (s *Store) SearchProducts(filtre model.ProductFilter) ([]model.Product, error) {
	actifs, err := s.ListProducts(false)
	if err != nil {
		return nil, fmt.Errorf("recherche de produits : %w", err)
	}

	resultats := []model.Product{} // vide et pas nil, pour avoir [] en JSON
	for _, p := range actifs {
		if filtre.Match(p) {
			resultats = append(resultats, p)
		}
	}
	return resultats, nil
}
