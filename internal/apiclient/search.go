package apiclient

import (
	"fmt"
	"net/url"
	"strconv"

	"e-commerce/internal/model"
)

// SearchProducts cherche dans le catalogue les produits actifs qui répondent
// à tous les critères de filtre (GET /products). Les critères vides ne sont
// pas envoyés dans l'URL.
func (c *Client) SearchProducts(filtre model.ProductFilter) ([]model.Product, error) {
	query := url.Values{}
	if filtre.Name != "" {
		query.Set("name", filtre.Name)
	}
	if filtre.Description != "" {
		query.Set("description", filtre.Description)
	}
	if filtre.Category != "" {
		query.Set("category", filtre.Category)
	}
	ajouterBorne(query, "price_ht_min", filtre.MinPriceHT)
	ajouterBorne(query, "price_ht_max", filtre.MaxPriceHT)
	ajouterBorne(query, "price_ttc_min", filtre.MinPriceTTC)
	ajouterBorne(query, "price_ttc_max", filtre.MaxPriceTTC)

	chemin := "/products"
	if len(query) > 0 {
		chemin += "?" + query.Encode() // url.Values encode les valeurs (accents, espaces…)
	}

	var out struct {
		Data []model.Product `json:"data"`
	}
	if err := c.call("GET", chemin, nil, &out); err != nil {
		return nil, fmt.Errorf("recherche de produits : %w", err)
	}
	return out.Data, nil
}

// ajouterBorne ajoute une borne de prix au query string si elle existe :
// un pointeur nil veut dire « pas de borne » de ce côté.
func ajouterBorne(query url.Values, nom string, borne *int64) {
	if borne != nil {
		query.Set(nom, strconv.FormatInt(*borne, 10))
	}
}
