package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// cartBody met le panier dans l'enveloppe {message, data} commune à l'API.
func cartBody(message string, cart model.Cart) map[string]any {
	return map[string]any{
		"message": message,
		"data":    cart,
	}
}

// loadCart relit le panier après une modification. Si la lecture échoue, elle
// écrit la réponse 500 et ok vaut false.
func (a *API) loadCart(w http.ResponseWriter, userID int64) (cart model.Cart, ok bool) {
	cart, err := a.store.CartByUser(userID)
	if err != nil {
		log.Printf("panier : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return model.Cart{}, false
	}
	return cart, true
}

// handleShowCart renvoie le panier du client connecté (GET /cart).
// Le panier est celui de currentUser : le jeton suffit, pas d'identifiant d'URL.
func (a *API) handleShowCart(w http.ResponseWriter, r *http.Request) {
	cart, ok := a.loadCart(w, currentUser(r).ID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, cartBody("panier du client", cart))
}

// handleAddCartItem ajoute un produit au panier (POST /cart/items). S'il y est
// déjà, les quantités s'additionnent.
func (a *API) handleAddCartItem(w http.ResponseWriter, r *http.Request) {
	var req model.CartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}
	reference := strings.TrimSpace(req.ProductID)
	if reference == "" {
		writeError(w, http.StatusBadRequest, "l'identifiant du produit est requis")
		return
	}

	userID := currentUser(r).ID
	err := a.store.AddCartItem(userID, reference, req.Quantity)
	switch {
	case errors.Is(err, store.ErrInvalidQuantity):
		writeError(w, http.StatusBadRequest, "la quantité doit être au moins 1")
		return
	case errors.Is(err, store.ErrProductNotFound):
		writeError(w, http.StatusNotFound, "produit introuvable")
		return
	case errors.Is(err, store.ErrProductInactive):
		writeError(w, http.StatusBadRequest, "produit indisponible")
		return
	case err != nil:
		log.Printf("addCartItem : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	cart, ok := a.loadCart(w, userID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusCreated, cartBody("produit ajouté au panier", cart))
}

// handleUpdateCartItem remplace la quantité d'un produit du panier
// (PUT /cart/items/{id}). L'id de l'URL est la référence du produit.
func (a *API) handleUpdateCartItem(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("id")

	var req model.CartQuantityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}

	userID := currentUser(r).ID
	err := a.store.SetCartItemQuantity(userID, reference, req.Quantity)
	switch {
	case errors.Is(err, store.ErrInvalidQuantity):
		writeError(w, http.StatusBadRequest, "la quantité doit être au moins 1")
		return
	case errors.Is(err, store.ErrCartItemNotFound), errors.Is(err, store.ErrProductNotFound):
		writeError(w, http.StatusNotFound, "produit absent du panier")
		return
	case err != nil:
		log.Printf("updateCartItem : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	cart, ok := a.loadCart(w, userID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, cartBody("quantité mise à jour", cart))
}

// handleRemoveCartItem retire un produit du panier (DELETE /cart/items/{id}).
func (a *API) handleRemoveCartItem(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("id")

	userID := currentUser(r).ID
	err := a.store.RemoveCartItem(userID, reference)
	switch {
	case errors.Is(err, store.ErrCartItemNotFound), errors.Is(err, store.ErrProductNotFound):
		writeError(w, http.StatusNotFound, "produit absent du panier")
		return
	case err != nil:
		log.Printf("removeCartItem : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	cart, ok := a.loadCart(w, userID)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, cartBody("produit retiré du panier", cart))
}
