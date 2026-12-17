package apiclient

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"e-commerce/internal/api"
	"e-commerce/internal/mailer"
	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// TestCartEndToEnd vérifie le contrat entre le client HTTP et le vrai routeur :
// mêmes routes, mêmes corps JSON, mêmes codes HTTP. Le jeton est celui d'un
// client, car le panier est celui de l'utilisateur connecté.
func TestCartEndToEnd(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open() : %v", err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Seed(); err != nil { // les produits de démonstration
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

	cart, err := c.Cart()
	if err != nil {
		t.Fatalf("Cart() : %v", err)
	}
	if cart.ID != "BSK-ALICE1" || len(cart.Items) != 0 {
		t.Fatalf("Cart() = %+v ; attendu BSK-ALICE1 vide", cart)
	}

	// Ajout de deux thés (4,50 € HT, TVA 5,5 % : 4,75 € TTC).
	cart, err = c.AddToCart("PDT-THE001", 2)
	if err != nil {
		t.Fatalf("AddToCart() : %v", err)
	}
	want := model.CartItem{ProductID: "PDT-THE001", Name: "Thé vert bio 100 g", UnitPriceTTC: 475, Quantity: 2, Available: true}
	if len(cart.Items) != 1 || cart.Items[0] != want {
		t.Fatalf("panier = %+v ; attendu [%+v]", cart.Items, want)
	}
	if cart.Total() != 950 {
		t.Errorf("Total() = %d ; attendu 950", cart.Total())
	}

	// Même produit une fois de plus : 2 + 1 = 3.
	cart, err = c.AddToCart("PDT-THE001", 1)
	if err != nil {
		t.Fatalf("second AddToCart() : %v", err)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 3 {
		t.Errorf("panier = %+v ; attendu une ligne à 3 exemplaires", cart.Items)
	}

	cart, err = c.SetCartQuantity("PDT-THE001", 5)
	if err != nil {
		t.Fatalf("SetCartQuantity() : %v", err)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 5 {
		t.Errorf("panier = %+v ; attendu une ligne à 5 exemplaires", cart.Items)
	}

	cart, err = c.RemoveFromCart("PDT-THE001")
	if err != nil {
		t.Fatalf("RemoveFromCart() : %v", err)
	}
	if len(cart.Items) != 0 {
		t.Errorf("panier = %+v ; attendu vide", cart)
	}

	_, err = c.AddToCart("PDT-ABSENT", 1)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("AddToCart() inconnu = %v ; attendu *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d ; attendu %d", apiErr.StatusCode, http.StatusNotFound)
	}

	// Un produit désindexé par l'admin (PDT-CLAVIE figure dans une commande)
	// ne peut plus entrer dans un panier : l'API répond 400.
	if _, err := st.DeleteProduct("PDT-CLAVIE"); err != nil {
		t.Fatalf("DeleteProduct() : %v", err)
	}
	_, err = c.AddToCart("PDT-CLAVIE", 1)
	var inactiveErr *APIError
	if !errors.As(err, &inactiveErr) {
		t.Fatalf("AddToCart() désindexé = %v ; attendu *APIError", err)
	}
	if inactiveErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d ; attendu %d", inactiveErr.StatusCode, http.StatusBadRequest)
	}
}
