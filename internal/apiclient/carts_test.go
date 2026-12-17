package apiclient

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"e-commerce/internal/model"
)

// testCart renvoie un panier de référence pour les tests. newProductTestClient et
// writeData viennent de products_test.go : mêmes helpers pour tout le client.
func testCart() model.Cart {
	return model.Cart{
		ID: "BSK-TEST01",
		Items: []model.CartItem{
			{ProductID: "PDT-TEST01", Name: "Thé vert bio 100 g", UnitPriceTTC: 475, Quantity: 2, Available: true},
		},
	}
}

func TestClientCart(t *testing.T) {
	want := testCart()
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/cart" {
			t.Errorf("requête = %s %s ; attendu GET /cart", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		writeData(t, w, want)
	})

	got, err := c.Cart()
	if err != nil {
		t.Fatalf("Cart() : %v", err)
	}
	if got.ID != want.ID || len(got.Items) != 1 || got.Items[0] != want.Items[0] {
		t.Errorf("Cart() = %+v ; attendu %+v", got, want)
	}
}

func TestAddToCart(t *testing.T) {
	want := testCart()
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cart/items" {
			t.Errorf("requête = %s %s ; attendu POST /cart/items", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		var got model.CartItemRequest
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("décodage du corps : %v", err)
			http.Error(w, "corps invalide", http.StatusBadRequest)
			return
		}
		if got.ProductID != "PDT-TEST01" || got.Quantity != 2 {
			t.Errorf("corps = %+v ; attendu PDT-TEST01 × 2", got)
		}
		w.WriteHeader(http.StatusCreated)
		writeData(t, w, want)
	})

	got, err := c.AddToCart("PDT-TEST01", 2)
	if err != nil {
		t.Fatalf("AddToCart() : %v", err)
	}
	if got.ID != want.ID || len(got.Items) != 1 {
		t.Errorf("AddToCart() = %+v ; attendu %+v", got, want)
	}
}

func TestSetCartQuantity(t *testing.T) {
	want := testCart()
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/cart/items/PDT-TEST01" {
			t.Errorf("requête = %s %s ; attendu PUT /cart/items/PDT-TEST01", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		var got model.CartQuantityRequest
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("décodage du corps : %v", err)
			http.Error(w, "corps invalide", http.StatusBadRequest)
			return
		}
		if got.Quantity != 3 {
			t.Errorf("quantity = %d ; attendu 3", got.Quantity)
		}
		writeData(t, w, want)
	})

	got, err := c.SetCartQuantity("PDT-TEST01", 3)
	if err != nil {
		t.Fatalf("SetCartQuantity() : %v", err)
	}
	if got.ID != want.ID {
		t.Errorf("SetCartQuantity() = %+v ; attendu %+v", got, want)
	}
}

func TestRemoveFromCart(t *testing.T) {
	want := model.Cart{ID: "BSK-TEST01", Items: []model.CartItem{}}
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/cart/items/PDT-TEST01" {
			t.Errorf("requête = %s %s ; attendu DELETE /cart/items/PDT-TEST01", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		writeData(t, w, want)
	})

	got, err := c.RemoveFromCart("PDT-TEST01")
	if err != nil {
		t.Fatalf("RemoveFromCart() : %v", err)
	}
	if len(got.Items) != 0 {
		t.Errorf("RemoveFromCart() = %+v ; attendu un panier vide", got)
	}
}

func TestCartAPIError(t *testing.T) {
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "produit introuvable"})
	})

	_, err := c.AddToCart("PDT-ABSENT", 1)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("AddToCart() = %v ; attendu *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d ; attendu %d", apiErr.StatusCode, http.StatusNotFound)
	}
	if apiErr.Message != "produit introuvable" {
		t.Errorf("Message = %q ; attendu %q", apiErr.Message, "produit introuvable")
	}
}
