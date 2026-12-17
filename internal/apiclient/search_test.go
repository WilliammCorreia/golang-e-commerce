package apiclient

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"e-commerce/internal/model"
)

// TestSearchProducts vérifie que chaque critère part bien dans la query string
// et que la réponse est décodée.
func TestSearchProducts(t *testing.T) {
	minHT, maxHT := int64(1000), int64(8000)
	minTTC, maxTTC := int64(1200), int64(9600)
	filtre := model.ProductFilter{
		Name: "clavier", Description: "azerty", Category: "informatique",
		MinPriceHT: &minHT, MaxPriceHT: &maxHT,
		MinPriceTTC: &minTTC, MaxPriceTTC: &maxTTC,
	}
	attendu := map[string]string{
		"name": "clavier", "description": "azerty", "category": "informatique",
		"price_ht_min": "1000", "price_ht_max": "8000",
		"price_ttc_min": "1200", "price_ttc_max": "9600",
	}
	want := []model.Product{testProduct()}

	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/products" {
			t.Errorf("requête = %s %s ; attendu GET /products", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		q := r.URL.Query()
		for cle, valeur := range attendu {
			if got := q.Get(cle); got != valeur {
				t.Errorf("paramètre %s = %q ; attendu %q", cle, got, valeur)
			}
		}
		writeData(t, w, want)
	})

	got, err := c.SearchProducts(filtre)
	if err != nil {
		t.Fatalf("SearchProducts() : %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Errorf("SearchProducts() = %+v ; attendu %+v", got, want)
	}
}

// TestSearchProductsFiltreVide : sans critère, aucune query string n'est ajoutée.
func TestSearchProductsFiltreVide(t *testing.T) {
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/products" || r.URL.RawQuery != "" {
			t.Errorf("URL = %s ; attendu /products sans query string", r.URL.RequestURI())
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		writeData(t, w, []model.Product{})
	})

	got, err := c.SearchProducts(model.ProductFilter{})
	if err != nil {
		t.Fatalf("SearchProducts() : %v", err)
	}
	if len(got) != 0 {
		t.Errorf("SearchProducts() = %+v ; attendu une liste vide", got)
	}
}

func TestSearchProductsError(t *testing.T) {
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "le prix HT minimum dépasse le prix maximum"})
	})

	_, err := c.SearchProducts(model.ProductFilter{})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("SearchProducts() = %v ; attendu *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d ; attendu %d", apiErr.StatusCode, http.StatusBadRequest)
	}
	if apiErr.Message == "" {
		t.Error("Message vide")
	}
}
