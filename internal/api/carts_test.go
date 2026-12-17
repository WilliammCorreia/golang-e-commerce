package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"e-commerce/internal/mailer"
	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// newCartRouter ouvre une base temporaire remplie par le seed (il faut des
// produits au catalogue) et renvoie le routeur, le store et un jeton de session
// pour alice@example.com.
func newCartRouter(t *testing.T) (http.Handler, *store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open() : %v", err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Seed(); err != nil {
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
	return NewRouter(st, mailer.LogMailer{}), st, token
}

// decodeCart lit la partie data d'une réponse du panier. serveAs, decodeData
// et decodeError viennent de products_test.go : mêmes helpers pour toute l'API.
func decodeCart(t *testing.T, rec *httptest.ResponseRecorder) model.Cart {
	t.Helper()
	var cart model.Cart
	decodeData(t, rec, &cart)
	return cart
}

func TestCartRequiresAuth(t *testing.T) {
	h, _, _ := newCartRouter(t)

	requests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/cart", ""},
		{http.MethodPost, "/cart/items", `{"product_id":"PDT-THE001","quantity":1}`},
		{http.MethodPut, "/cart/items/PDT-THE001", `{"quantity":2}`},
		{http.MethodDelete, "/cart/items/PDT-THE001", ""},
	}

	for _, rq := range requests {
		t.Run(rq.method+" "+rq.path, func(t *testing.T) {
			rec := serveAs(t, h, "", rq.method, rq.path, rq.body)
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("code = %d ; attendu %d", rec.Code, http.StatusUnauthorized)
			}
		})
	}
}

func TestShowCart(t *testing.T) {
	h, _, token := newCartRouter(t)

	rec := serveAs(t, h, token, http.MethodGet, "/cart", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		Message string     `json:"message"`
		Data    model.Cart `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("décodage de la réponse : %v", err)
	}
	if body.Message == "" {
		t.Error("message vide")
	}
	if body.Data.ID != "BSK-ALICE1" {
		t.Errorf("référence = %q ; attendu BSK-ALICE1", body.Data.ID)
	}
	if body.Data.Items == nil || len(body.Data.Items) != 0 {
		t.Errorf("lignes = %+v ; attendu une liste vide", body.Data.Items)
	}
}

func TestAddCartItem(t *testing.T) {
	h, _, token := newCartRouter(t)

	rec := serveAs(t, h, token, http.MethodPost, "/cart/items", `{"product_id":"PDT-THE001","quantity":2}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	cart := decodeCart(t, rec)
	want := model.CartItem{ProductID: "PDT-THE001", Name: "Thé vert bio 100 g", UnitPriceTTC: 475, Quantity: 2, Available: true}
	if len(cart.Items) != 1 || cart.Items[0] != want {
		t.Errorf("lignes = %+v ; attendu [%+v]", cart.Items, want)
	}
	if got := cart.Total(); got != 950 {
		t.Errorf("Total() = %d ; attendu 950 (2 × 4,75 €)", got)
	}

	// Deuxième ajout du même produit : la quantité s'additionne (2 + 1 = 3).
	rec = serveAs(t, h, token, http.MethodPost, "/cart/items", `{"product_id":"PDT-THE001","quantity":1}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("second code = %d ; attendu %d (%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	cart = decodeCart(t, rec)
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 3 {
		t.Errorf("lignes = %+v ; attendu une ligne à 3 exemplaires", cart.Items)
	}
}

func TestAddCartItemInvalid(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantCode int
	}{
		{"produit inconnu", `{"product_id":"PDT-ABSENT","quantity":1}`, http.StatusNotFound},
		{"identifiant vide", `{"product_id":" ","quantity":1}`, http.StatusBadRequest},
		{"quantité nulle", `{"product_id":"PDT-THE001","quantity":0}`, http.StatusBadRequest},
		{"quantité négative", `{"product_id":"PDT-THE001","quantity":-3}`, http.StatusBadRequest},
		{"pas du JSON", `{`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _, token := newCartRouter(t)
			rec := serveAs(t, h, token, http.MethodPost, "/cart/items", tt.body)
			if rec.Code != tt.wantCode {
				t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, tt.wantCode, rec.Body.String())
			}
			if msg := decodeError(t, rec); msg == "" {
				t.Error("message d'erreur vide")
			}
		})
	}
}

func TestUpdateCartItem(t *testing.T) {
	h, _, token := newCartRouter(t)
	if rec := serveAs(t, h, token, http.MethodPost, "/cart/items", `{"product_id":"PDT-THE001","quantity":2}`); rec.Code != http.StatusCreated {
		t.Fatalf("ajout : code = %d (%s)", rec.Code, rec.Body.String())
	}

	rec := serveAs(t, h, token, http.MethodPut, "/cart/items/PDT-THE001", `{"quantity":5}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	cart := decodeCart(t, rec)
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 5 {
		t.Errorf("lignes = %+v ; attendu une ligne à 5 exemplaires", cart.Items)
	}

	invalid := []struct {
		name      string
		reference string
		body      string
		wantCode  int
	}{
		{"produit pas dans le panier", "PDT-CAHIER", `{"quantity":1}`, http.StatusNotFound},
		{"produit inconnu", "PDT-ABSENT", `{"quantity":1}`, http.StatusNotFound},
		{"quantité nulle", "PDT-THE001", `{"quantity":0}`, http.StatusBadRequest},
		{"pas du JSON", "PDT-THE001", `{`, http.StatusBadRequest},
	}

	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveAs(t, h, token, http.MethodPut, "/cart/items/"+tt.reference, tt.body)
			if rec.Code != tt.wantCode {
				t.Errorf("code = %d ; attendu %d (%s)", rec.Code, tt.wantCode, rec.Body.String())
			}
		})
	}
}

func TestRemoveCartItem(t *testing.T) {
	h, _, token := newCartRouter(t)
	for _, body := range []string{
		`{"product_id":"PDT-THE001","quantity":2}`,
		`{"product_id":"PDT-CAHIER","quantity":1}`,
	} {
		if rec := serveAs(t, h, token, http.MethodPost, "/cart/items", body); rec.Code != http.StatusCreated {
			t.Fatalf("ajout : code = %d (%s)", rec.Code, rec.Body.String())
		}
	}

	rec := serveAs(t, h, token, http.MethodDelete, "/cart/items/PDT-CAHIER", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	cart := decodeCart(t, rec)
	if len(cart.Items) != 1 || cart.Items[0].ProductID != "PDT-THE001" {
		t.Errorf("lignes = %+v ; attendu la seule ligne PDT-THE001", cart.Items)
	}

	for _, reference := range []string{"PDT-CAHIER", "PDT-ABSENT"} {
		rec := serveAs(t, h, token, http.MethodDelete, "/cart/items/"+reference, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("DELETE %s : code = %d ; attendu %d", reference, rec.Code, http.StatusNotFound)
		}
	}
}

// TestCartIsPerUser vérifie que chaque client ne voit que son propre panier.
func TestCartIsPerUser(t *testing.T) {
	h, st, aliceToken := newCartRouter(t)

	charlie, err := st.UserByEmail("charlie@example.com")
	if err != nil {
		t.Fatalf("UserByEmail() : %v", err)
	}
	const charlieToken = "jeton-charlie-de-test"
	if err := st.CreateSession(charlie.ID, charlieToken); err != nil {
		t.Fatalf("CreateSession() : %v", err)
	}

	if rec := serveAs(t, h, aliceToken, http.MethodPost, "/cart/items", `{"product_id":"PDT-THE001","quantity":1}`); rec.Code != http.StatusCreated {
		t.Fatalf("ajout d'alice : code = %d (%s)", rec.Code, rec.Body.String())
	}

	rec := serveAs(t, h, charlieToken, http.MethodGet, "/cart", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	cart := decodeCart(t, rec)
	if cart.ID == "BSK-ALICE1" {
		t.Errorf("charlie a reçu le panier d'alice (%q)", cart.ID)
	}
	if len(cart.Items) != 0 {
		t.Errorf("lignes de charlie = %+v ; attendu vide", cart.Items)
	}
}

// TestAddCartItemDesindexe : un produit retiré du catalogue par l'admin
// (désindexé, car il figure dans une commande) ne peut plus être ajouté.
func TestAddCartItemDesindexe(t *testing.T) {
	h, st, token := newCartRouter(t)

	archived, err := st.DeleteProduct("PDT-CLAVIE") // figure dans CMD-ALICE1
	if err != nil || !archived {
		t.Fatalf("DeleteProduct() = (%t, %v) ; attendu (true, nil)", archived, err)
	}

	rec := serveAs(t, h, token, http.MethodPost, "/cart/items", `{"product_id":"PDT-CLAVIE","quantity":1}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if msg := decodeError(t, rec); msg != "produit indisponible" {
		t.Errorf("message = %q ; attendu %q", msg, "produit indisponible")
	}
}
