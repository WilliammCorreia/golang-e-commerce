package apiclient

import (
	"fmt"
	"net/http"
	"net/url"

	"e-commerce/internal/model"
)

// orderPath renvoie le chemin d'une commande, par exemple /orders/CMD-1F2S8B.
func orderPath(prefix, id string) string {
	return prefix + "/" + url.PathEscape(id)
}

// ListOrders renvoie les commandes du client connecté.
func (c *Client) ListOrders() ([]model.Order, error) {
	var out struct {
		Data []model.Order `json:"data"`
	}
	if err := c.call(http.MethodGet, "/orders", nil, &out); err != nil {
		return nil, fmt.Errorf("lecture des commandes : %w", err)
	}
	return out.Data, nil
}

// GetOrder renvoie une commande du client connecté, par exemple "CMD-1F2S8B".
func (c *Client) GetOrder(id string) (model.Order, error) {
	var out struct {
		Data model.Order `json:"data"`
	}
	if err := c.call(http.MethodGet, orderPath("/orders", id), nil, &out); err != nil {
		return model.Order{}, fmt.Errorf("lecture de la commande : %w", err)
	}
	return out.Data, nil
}

// PayCart paie le panier avec la carte saisie et renvoie la commande créée.
// L'API vérifie la carte et n'en garde que les 4 derniers chiffres.
func (c *Client) PayCart(card model.Card) (model.Order, error) {
	var out struct {
		Data model.Order `json:"data"`
	}
	if err := c.call(http.MethodPost, "/orders", card, &out); err != nil {
		return model.Order{}, fmt.Errorf("paiement : %w", err)
	}
	return out.Data, nil
}

// AdminListOrders renvoie les commandes de tous les clients.
func (c *Client) AdminListOrders() ([]model.Order, error) {
	var out struct {
		Data []model.Order `json:"data"`
	}
	if err := c.call(http.MethodGet, "/admin/orders", nil, &out); err != nil {
		return nil, fmt.Errorf("lecture des commandes : %w", err)
	}
	return out.Data, nil
}

// AdminUpdateOrderStatus change le statut d'une commande et renvoie la commande à jour.
func (c *Client) AdminUpdateOrderStatus(id string, status model.OrderStatus, reason string) (model.Order, error) {
	body := model.StatusUpdate{Status: status, Reason: reason}
	var out struct {
		Data model.Order `json:"data"`
	}
	if err := c.call(http.MethodPatch, orderPath("/admin/orders", id)+"/status", body, &out); err != nil {
		return model.Order{}, fmt.Errorf("changement de statut : %w", err)
	}
	return out.Data, nil
}

// AdminCreateOrder crée une commande en attente pour un client, à partir de produits.
func (c *Client) AdminCreateOrder(req model.AdminOrderRequest) (model.Order, error) {
	var out struct {
		Data model.Order `json:"data"`
	}
	if err := c.call(http.MethodPost, "/admin/orders", req, &out); err != nil {
		return model.Order{}, fmt.Errorf("création de la commande : %w", err)
	}
	return out.Data, nil
}
