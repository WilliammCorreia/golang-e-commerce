package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// orderBody met la réponse dans l'enveloppe {message, data} commune à l'API.
func orderBody(message string, data any) map[string]any {
	return map[string]any{"message": message, "data": data}
}

// serverError note l'erreur dans les logs et répond 500 sans donner de détail.
func serverError(w http.ResponseWriter, where string, err error) {
	log.Printf("%s : %v", where, err)
	writeError(w, http.StatusInternalServerError, "une erreur est survenue")
}

// handleListOrders renvoie les commandes du client connecté (GET /orders).
func (a *API) handleListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := a.store.ListOrdersByUser(currentUser(r).ID)
	if err != nil {
		serverError(w, "listOrders", err)
		return
	}
	writeJSON(w, http.StatusOK, orderBody("commandes du client", orders))
}

// handleShowOrder renvoie une commande du client connecté (GET /orders/{id}).
func (a *API) handleShowOrder(w http.ResponseWriter, r *http.Request) {
	order, err := a.store.GetOrderForUser(r.PathValue("id"), currentUser(r).ID)
	if errors.Is(err, store.ErrOrderNotFound) {
		writeError(w, http.StatusNotFound, "commande introuvable")
		return
	}
	if err != nil {
		serverError(w, "showOrder", err)
		return
	}
	writeJSON(w, http.StatusOK, orderBody("détail de la commande", order))
}

// handlePayCart paie le panier avec la carte reçue et crée la commande (POST /orders).
// On ne garde de la carte que ses 4 derniers chiffres et sa date d'expiration.
func (a *API) handlePayCart(w http.ResponseWriter, r *http.Request) {
	var card model.Card
	if err := json.NewDecoder(r.Body).Decode(&card); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}
	if err := card.Validate(time.Now()); err != nil {
		writeError(w, http.StatusBadRequest, err.Error()) // ex. « carte expirée »
		return
	}

	order, err := a.store.PayCart(currentUser(r).ID, card.Last4(), card.Expiry)
	switch {
	case errors.Is(err, store.ErrCartEmpty):
		writeError(w, http.StatusBadRequest, "le panier est vide")
		return
	case errors.Is(err, store.ErrProductInactive):
		writeError(w, http.StatusBadRequest, "un produit du panier n'est plus disponible, retirez-le avant de payer")
		return
	case err != nil:
		serverError(w, "payCart", err)
		return
	}
	writeJSON(w, http.StatusCreated, orderBody("paiement accepté", order))
}

// handleAdminListOrders renvoie les commandes de tous les clients (GET /admin/orders).
func (a *API) handleAdminListOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := a.store.ListAllOrders()
	if err != nil {
		serverError(w, "adminListOrders", err)
		return
	}
	writeJSON(w, http.StatusOK, orderBody("toutes les commandes", orders))
}

// handleAdminShowOrder renvoie n'importe quelle commande (GET /admin/orders/{id}).
func (a *API) handleAdminShowOrder(w http.ResponseWriter, r *http.Request) {
	order, err := a.store.GetOrder(r.PathValue("id"))
	if errors.Is(err, store.ErrOrderNotFound) {
		writeError(w, http.StatusNotFound, "commande introuvable")
		return
	}
	if err != nil {
		serverError(w, "adminShowOrder", err)
		return
	}
	writeJSON(w, http.StatusOK, orderBody("détail de la commande", order))
}

// handleAdminUpdateOrderStatus change le statut d'une commande (PATCH /admin/orders/{id}/status).
func (a *API) handleAdminUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	var req model.StatusUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}

	id := r.PathValue("id")
	err := a.store.UpdateOrderStatus(id, req.Status, req.Reason)
	switch {
	case errors.Is(err, store.ErrInvalidStatus), errors.Is(err, store.ErrCancelReasonRequired):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, store.ErrOrderNotFound):
		writeError(w, http.StatusNotFound, "commande introuvable")
		return
	case err != nil:
		serverError(w, "updateOrderStatus", err)
		return
	}

	order, err := a.store.GetOrder(id)
	if err != nil {
		serverError(w, "updateOrderStatus", err)
		return
	}
	writeJSON(w, http.StatusOK, orderBody("statut mis à jour", order))
}

// handleAdminCreateOrder crée une commande en attente pour un client (POST /admin/orders).
func (a *API) handleAdminCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req model.AdminOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}

	order, err := a.store.CreateOrderForUser(req.UserEmail, req.Items)
	switch {
	case errors.Is(err, store.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "client introuvable")
		return
	case errors.Is(err, store.ErrProductNotFound):
		writeError(w, http.StatusNotFound, err.Error()) // le message cite la référence
		return
	case errors.Is(err, store.ErrCartEmpty):
		writeError(w, http.StatusBadRequest, "ajoutez au moins un produit")
		return
	case errors.Is(err, store.ErrInvalidQuantity), errors.Is(err, store.ErrProductInactive):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		serverError(w, "adminCreateOrder", err)
		return
	}
	writeJSON(w, http.StatusCreated, orderBody("commande créée", order))
}
