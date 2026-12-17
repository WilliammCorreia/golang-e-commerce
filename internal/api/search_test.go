package api

import (
	"net/http"
	"slices"
	"testing"

	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// produitsDeTest remplit le catalogue : trois produits actifs (un clavier, un
// thé, un écran) et un produit désindexé qui ne doit jamais ressortir.
func produitsDeTest(t *testing.T, st *store.Store) {
	t.Helper()
	for _, p := range []model.Product{
		{ID: "PDT-CLAVIE", Name: "Clavier mécanique",
			Description: "Clavier compact à switches rouges, disposition AZERTY.",
			Category:    "informatique", PriceHT: 5999, TVABP: 2000, Active: true},
		{ID: "PDT-THE001", Name: "Thé vert bio 100 g",
			Description: "Thé vert sencha issu de l'agriculture biologique.",
			Category:    "alimentation", PriceHT: 450, TVABP: 550, Active: true},
		{ID: "PDT-ECRAN1", Name: "Écran 27 pouces QHD",
			Description: "Écran IPS 2560 × 1440, 165 Hz, pied réglable.",
			Category:    "informatique", PriceHT: 24999, TVABP: 2000, Active: true},
		{ID: "PDT-ANCIEN", Name: "Vieux clavier",
			Description: "Ancien modèle désindexé.",
			Category:    "informatique", PriceHT: 1999, TVABP: 2000, Active: false},
	} {
		if err := st.CreateProduct(p); err != nil {
			t.Fatalf("CreateProduct(%s) : %v", p.ID, err)
		}
	}
}

// references renvoie les références des produits, pour comparer les résultats.
func references(produits []model.Product) []string {
	refs := make([]string, 0, len(produits))
	for _, p := range produits {
		refs = append(refs, p.ID)
	}
	return refs
}

func TestSearchProductsRequiresAuth(t *testing.T) {
	h, st, token := newProductRouter(t)
	produitsDeTest(t, st)

	if rec := serveAs(t, h, "", http.MethodGet, "/products", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("sans jeton : code = %d ; attendu %d", rec.Code, http.StatusUnauthorized)
	}
	if rec := serveAs(t, h, token, http.MethodGet, "/products", ""); rec.Code != http.StatusOK {
		t.Errorf("avec jeton : code = %d ; attendu %d", rec.Code, http.StatusOK)
	}
}

// TestSearchProducts vérifie les cinq critères combinables via la query string.
func TestSearchProducts(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"sans critère : tout le catalogue actif", "",
			[]string{"PDT-CLAVIE", "PDT-THE001", "PDT-ECRAN1"}},
		{"nom partiel sans majuscules", "?name=CLAVIER",
			[]string{"PDT-CLAVIE"}},
		{"nom accentué, encodé en URL", "?name=%C3%89CRAN",
			[]string{"PDT-ECRAN1"}},
		{"description partielle", "?description=biologique",
			[]string{"PDT-THE001"}},
		{"catégorie", "?category=informatique",
			[]string{"PDT-CLAVIE", "PDT-ECRAN1"}},
		{"fourchette de prix HT", "?price_ht_min=400&price_ht_max=1000",
			[]string{"PDT-THE001"}},
		{"fourchette de prix TTC", "?price_ttc_min=5000&price_ttc_max=35000",
			[]string{"PDT-CLAVIE", "PDT-ECRAN1"}},
		{"critères combinés", "?name=%C3%A9&category=informatique&price_ttc_max=10000",
			[]string{"PDT-CLAVIE"}},
		{"aucun résultat", "?name=absent",
			[]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, st, token := newProductRouter(t)
			produitsDeTest(t, st)

			rec := serveAs(t, h, token, http.MethodGet, "/products"+tt.query, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
			}
			got := decodeProducts(t, rec)
			if got == nil {
				t.Fatal("data = null ; attendu [] pour une liste vide")
			}
			if refs := references(got); !slices.Equal(refs, tt.want) {
				t.Errorf("résultats = %v ; attendu %v", refs, tt.want)
			}
		})
	}
}

func TestSearchProductsInvalid(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{"prix HT minimum pas un nombre", "?price_ht_min=abc"},
		{"prix HT maximum négatif", "?price_ht_max=-5"},
		{"prix TTC minimum à virgule", "?price_ttc_min=1.5"},
		{"fourchette HT à l'envers", "?price_ht_min=1000&price_ht_max=500"},
		{"fourchette TTC à l'envers", "?price_ttc_min=2000&price_ttc_max=1000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, st, token := newProductRouter(t)
			produitsDeTest(t, st)

			rec := serveAs(t, h, token, http.MethodGet, "/products"+tt.query, "")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			if msg := decodeError(t, rec); msg == "" {
				t.Error("message d'erreur vide")
			}
		})
	}
}
