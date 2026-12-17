package apiclient

import (
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"

	"e-commerce/internal/api"
	"e-commerce/internal/mailer"
	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// references renvoie les références des produits, pour comparer les résultats.
func references(produits []model.Product) []string {
	refs := make([]string, 0, len(produits))
	for _, p := range produits {
		refs = append(refs, p.ID)
	}
	return refs
}

// TestSearchEndToEnd vérifie le contrat entre le client HTTP, le routeur et la
// base : critères dans l'URL, valeurs accentuées encodées, réponse JSON.
func TestSearchEndToEnd(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open() : %v", err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Seed(); err != nil { // le catalogue de démonstration
		t.Fatalf("Seed() : %v", err)
	}

	alice, err := st.UserByEmail("alice@example.com")
	if err != nil {
		t.Fatalf("UserByEmail() : %v", err)
	}
	const token = "jeton-alice-de-test"
	if err := st.CreateSession(alice.ID, token); err != nil {
		t.Fatalf("CreateSession() : %v", err)
	}

	srv := httptest.NewServer(api.NewRouter(st, mailer.LogMailer{}))
	t.Cleanup(srv.Close)
	c := New(srv.URL)
	c.SetToken(token)

	// Nom en majuscules et accentué : l'écran du seed doit ressortir.
	got, err := c.SearchProducts(model.ProductFilter{Name: "ÉCRAN"})
	if err != nil {
		t.Fatalf("SearchProducts(ÉCRAN) : %v", err)
	}
	if refs := references(got); !slices.Equal(refs, []string{"PDT-ECRAN1"}) {
		t.Errorf("SearchProducts(ÉCRAN) = %v ; attendu [PDT-ECRAN1]", refs)
	}

	// Critères combinés : catégorie + prix TTC maximum.
	maxTTC := int64(10000)
	got, err = c.SearchProducts(model.ProductFilter{Category: "informatique", MaxPriceTTC: &maxTTC})
	if err != nil {
		t.Fatalf("SearchProducts(informatique, TTC max) : %v", err)
	}
	if refs := references(got); !slices.Equal(refs, []string{"PDT-CLAVIE", "PDT-SOURIS"}) {
		t.Errorf("SearchProducts(informatique, TTC max) = %v ; attendu [PDT-CLAVIE PDT-SOURIS]", refs)
	}

	// Sans critère : tout le catalogue actif du seed.
	tous, err := c.SearchProducts(model.ProductFilter{})
	if err != nil {
		t.Fatalf("SearchProducts() : %v", err)
	}
	if len(tous) != 6 {
		t.Errorf("SearchProducts() a renvoyé %d produits ; attendu 6", len(tous))
	}
}
