package apiclient

import (
	"fmt"
	"net/url"

	"e-commerce/internal/model"
)

// productPath renvoie le chemin d'un produit, par exemple /admin/products/PDT-7D2K8N.
func productPath(reference string) string {
	return "/admin/products/" + url.PathEscape(reference)
}

// ListAdminProducts renvoie tous les produits, désindexés compris
// (GET /admin/products).
func (c *Client) ListAdminProducts() ([]model.Product, error) {
	var out struct {
		Data []model.Product `json:"data"`
	}

	if err := c.call("GET", "/admin/products", nil, &out); err != nil {
		return nil, fmt.Errorf("liste des produits : %w", err)
	}
	return out.Data, nil
}

// AdminProduct renvoie le produit reference (GET /admin/products/{id}).
func (c *Client) AdminProduct(reference string) (model.Product, error) {
	var out struct {
		Data model.Product `json:"data"`
	}

	if err := c.call("GET", productPath(reference), nil, &out); err != nil {
		return model.Product{}, fmt.Errorf("lecture du produit %s : %w", reference, err)
	}
	return out.Data, nil
}

// CreateProduct crée un produit (POST /admin/products). L'API génère la
// référence PDT- et renvoie le produit créé.
func (c *Client) CreateProduct(p model.Product) (model.Product, error) {
	var out struct {
		Data model.Product `json:"data"`
	}

	if err := c.call("POST", "/admin/products", productRequest(p), &out); err != nil {
		return model.Product{}, fmt.Errorf("création du produit : %w", err)
	}
	return out.Data, nil
}

// UpdateProduct modifie le produit p (PUT /admin/products/{id}). La référence
// est portée par l'URL : elle ne change pas.
func (c *Client) UpdateProduct(p model.Product) (model.Product, error) {
	var out struct {
		Data model.Product `json:"data"`
	}

	if err := c.call("PUT", productPath(p.ID), productRequest(p), &out); err != nil {
		return model.Product{}, fmt.Errorf("modification du produit %s : %w", p.ID, err)
	}
	return out.Data, nil
}

// DeleteProduct supprime le produit reference (DELETE /admin/products/{id}).
// archived vaut true quand l'API l'a seulement désindexé, parce qu'il est
// référencé par une commande ou un panier.
func (c *Client) DeleteProduct(reference string) (bool, error) {
	var out struct {
		Data struct {
			Archived bool `json:"archived"`
		} `json:"data"`
	}

	if err := c.call("DELETE", productPath(reference), nil, &out); err != nil {
		return false, fmt.Errorf("suppression du produit %s : %w", reference, err)
	}
	return out.Data.Archived, nil
}

// productRequest convertit un produit en corps de requête. L'identifiant n'y
// figure pas : il est porté par l'URL ou généré par l'API.
func productRequest(p model.Product) model.ProductRequest {
	tvaBP, active := p.TVABP, p.Active // on passe leur adresse : l'API les verra présents
	return model.ProductRequest{
		Name:        p.Name,
		Description: p.Description,
		Category:    p.Category,
		PriceHT:     p.PriceHT,
		TVABP:       &tvaBP,
		Active:      &active,
	}
}
