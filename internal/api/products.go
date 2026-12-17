package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"e-commerce/internal/ids"
	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// defaultTVABP est le taux retenu quand le corps ne précise pas tva_bp :
// 20 %, comme le DEFAULT de la table products.
const defaultTVABP = 2000

// validateProduct vérifie le corps envoyé par l'admin. Elle renvoie le message
// d'erreur à afficher, ou "" si la requête est valide.
func validateProduct(req model.ProductRequest) string {
	if strings.TrimSpace(req.Name) == "" {
		return "le nom du produit est requis"
	}
	if strings.TrimSpace(req.Category) == "" {
		return "la catégorie du produit est requise"
	}
	if req.PriceHT < 0 {
		return "le prix HT doit être positif ou nul"
	}
	if req.TVABP != nil && (*req.TVABP < 0 || *req.TVABP > 10000) {
		return "le taux de TVA doit être compris entre 0 et 10000 points de base"
	}
	return ""
}

// productFromRequest construit le produit à enregistrer. La référence et les
// deux valeurs déjà résolues (tvaBP, active) viennent du handler.
func productFromRequest(req model.ProductRequest, reference string, tvaBP int64, active bool) model.Product {
	return model.Product{
		ID:          reference,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Category:    strings.TrimSpace(req.Category),
		PriceHT:     req.PriceHT,
		TVABP:       tvaBP,
		Active:      active,
	}
}

// handleAdminListProducts renvoie tous les produits, désindexés compris.
func (a *API) handleAdminListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := a.store.ListProducts(true)
	if err != nil {
		log.Printf("listProducts : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "liste des produits",
		"data":    products,
	}
	writeJSON(w, http.StatusOK, body)
}

// handleAdminShowProduct renvoie le produit qui porte la référence de l'URL.
func (a *API) handleAdminShowProduct(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("id")
	p, err := a.store.GetProduct(reference)
	if errors.Is(err, store.ErrProductNotFound) {
		writeError(w, http.StatusNotFound, "produit introuvable")
		return
	}
	if err != nil {
		log.Printf("showProduct : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "produit demandé",
		"data":    p,
	}
	writeJSON(w, http.StatusOK, body)
}

// handleAdminCreateProduct crée un produit. La référence PDT- est générée ici ;
// le produit est actif et à 20 % de TVA si le corps ne précise rien.
func (a *API) handleAdminCreateProduct(w http.ResponseWriter, r *http.Request) {
	var req model.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}
	if msg := validateProduct(req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	reference, err := ids.New(ids.Product)
	if err != nil {
		log.Printf("createProduct : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	tvaBP := int64(defaultTVABP)
	if req.TVABP != nil {
		tvaBP = *req.TVABP
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	p := productFromRequest(req, reference, tvaBP, active)

	if err := a.store.CreateProduct(p); err != nil {
		if errors.Is(err, store.ErrProductReferenceTaken) {
			writeError(w, http.StatusConflict, "référence produit déjà utilisée")
			return
		}
		log.Printf("createProduct : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "produit créé",
		"data":    p,
	}
	writeJSON(w, http.StatusCreated, body)
}

// handleAdminUpdateProduct modifie le produit de l'URL. Une valeur absente du
// corps (tva_bp ou active) laisse celle du produit inchangée.
func (a *API) handleAdminUpdateProduct(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("id")

	var req model.ProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}
	if msg := validateProduct(req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	existing, err := a.store.GetProduct(reference)
	if errors.Is(err, store.ErrProductNotFound) {
		writeError(w, http.StatusNotFound, "produit introuvable")
		return
	}
	if err != nil {
		log.Printf("updateProduct : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	tvaBP, active := existing.TVABP, existing.Active
	if req.TVABP != nil {
		tvaBP = *req.TVABP
	}
	if req.Active != nil {
		active = *req.Active
	}
	p := productFromRequest(req, reference, tvaBP, active)

	if err := a.store.UpdateProduct(p); err != nil {
		if errors.Is(err, store.ErrProductNotFound) {
			writeError(w, http.StatusNotFound, "produit introuvable")
			return
		}
		log.Printf("updateProduct : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "produit modifié",
		"data":    p,
	}
	writeJSON(w, http.StatusOK, body)
}

// handleAdminDeleteProduct supprime le produit de l'URL. S'il est référencé par
// une commande ou un panier, il est seulement désindexé : la réponse
// l'indique avec archived.
func (a *API) handleAdminDeleteProduct(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("id")

	archived, err := a.store.DeleteProduct(reference)
	if errors.Is(err, store.ErrProductNotFound) {
		writeError(w, http.StatusNotFound, "produit introuvable")
		return
	}
	if err != nil {
		log.Printf("deleteProduct : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	message := "produit supprimé"
	if archived {
		message = "produit désindexé"
	}
	body := map[string]any{
		"message": message,
		"data":    map[string]bool{"archived": archived},
	}
	writeJSON(w, http.StatusOK, body)
}
