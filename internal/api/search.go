package api

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"e-commerce/internal/model"
)

// handleSearchProducts cherche dans le catalogue les produits qui répondent
// aux critères passés dans l'URL (GET /products). Tous les critères sont
// facultatifs et se combinent ; seuls les produits actifs sont renvoyés.
func (a *API) handleSearchProducts(w http.ResponseWriter, r *http.Request) {
	filtre, msg := filtreDeRecherche(r)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	produits, err := a.store.SearchProducts(filtre)
	if err != nil {
		log.Printf("searchProducts : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "résultats de la recherche",
		"data":    produits,
	}
	writeJSON(w, http.StatusOK, body)
}

// filtreDeRecherche lit les critères dans la query string :
//
//	?name=clavier&description=azerty&category=informatique
//	&price_ht_min=1000&price_ht_max=8000&price_ttc_min=1200&price_ttc_max=9600
//
// Les prix sont en centimes, comme partout dans l'API. Elle renvoie un message
// d'erreur (à répondre en 400) ou "" si tout est valide.
func filtreDeRecherche(r *http.Request) (model.ProductFilter, string) {
	q := r.URL.Query()
	filtre := model.ProductFilter{
		Name:        strings.TrimSpace(q.Get("name")),
		Description: strings.TrimSpace(q.Get("description")),
		Category:    strings.TrimSpace(q.Get("category")),
	}

	bornes := []struct {
		parametre string
		nom       string
		champ     **int64
	}{
		{"price_ht_min", "le prix HT minimum", &filtre.MinPriceHT},
		{"price_ht_max", "le prix HT maximum", &filtre.MaxPriceHT},
		{"price_ttc_min", "le prix TTC minimum", &filtre.MinPriceTTC},
		{"price_ttc_max", "le prix TTC maximum", &filtre.MaxPriceTTC},
	}
	for _, b := range bornes {
		prix, msg := centimesOptionnels(q.Get(b.parametre), b.nom)
		if msg != "" {
			return model.ProductFilter{}, msg
		}
		*b.champ = prix
	}

	if filtre.MinPriceHT != nil && filtre.MaxPriceHT != nil && *filtre.MinPriceHT > *filtre.MaxPriceHT {
		return model.ProductFilter{}, "le prix HT minimum dépasse le prix maximum"
	}
	if filtre.MinPriceTTC != nil && filtre.MaxPriceTTC != nil && *filtre.MinPriceTTC > *filtre.MaxPriceTTC {
		return model.ProductFilter{}, "le prix TTC minimum dépasse le prix maximum"
	}
	return filtre, ""
}

// centimesOptionnels lit une borne de prix. Un paramètre absent ou vide veut
// dire « pas de borne » (nil). Sinon, c'est un entier de centimes positif ou nul.
func centimesOptionnels(valeur, nom string) (*int64, string) {
	valeur = strings.TrimSpace(valeur)
	if valeur == "" {
		return nil, ""
	}
	centimes, err := strconv.ParseInt(valeur, 10, 64)
	if err != nil || centimes < 0 {
		return nil, nom + " doit être un nombre de centimes positif ou nul"
	}
	return &centimes, ""
}
