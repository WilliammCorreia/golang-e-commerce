package apiclient

import (
	"fmt"
	"net/url"

	"e-commerce/internal/model"
)

// cartPath renvoie le chemin d'une ligne du panier pour le produit reference,
// par exemple /cart/items/PDT-7D2K8N.
func cartPath(reference string) string {
	return "/cart/items/" + url.PathEscape(reference)
}

// Cart renvoie le panier du client connecté (GET /cart).
func (c *Client) Cart() (model.Cart, error) {
	var out struct {
		Data model.Cart `json:"data"`
	}

	if err := c.call("GET", "/cart", nil, &out); err != nil {
		return model.Cart{}, fmt.Errorf("lecture du panier : %w", err)
	}
	return out.Data, nil
}

// AddToCart ajoute quantity exemplaires du produit productID au panier
// (POST /cart/items) et renvoie le panier à jour.
func (c *Client) AddToCart(productID string, quantity int) (model.Cart, error) {
	req := model.CartItemRequest{ProductID: productID, Quantity: quantity}
	var out struct {
		Data model.Cart `json:"data"`
	}

	if err := c.call("POST", "/cart/items", req, &out); err != nil {
		return model.Cart{}, fmt.Errorf("ajout au panier : %w", err)
	}
	return out.Data, nil
}

// SetCartQuantity remplace la quantité du produit productID dans le panier
// (PUT /cart/items/{id}) et renvoie le panier à jour.
func (c *Client) SetCartQuantity(productID string, quantity int) (model.Cart, error) {
	req := model.CartQuantityRequest{Quantity: quantity}
	var out struct {
		Data model.Cart `json:"data"`
	}

	if err := c.call("PUT", cartPath(productID), req, &out); err != nil {
		return model.Cart{}, fmt.Errorf("modification de la quantité de %s : %w", productID, err)
	}
	return out.Data, nil
}

// RemoveFromCart retire le produit productID du panier (DELETE /cart/items/{id})
// et renvoie le panier à jour.
func (c *Client) RemoveFromCart(productID string) (model.Cart, error) {
	var out struct {
		Data model.Cart `json:"data"`
	}

	if err := c.call("DELETE", cartPath(productID), nil, &out); err != nil {
		return model.Cart{}, fmt.Errorf("retrait du panier de %s : %w", productID, err)
	}
	return out.Data, nil
}
