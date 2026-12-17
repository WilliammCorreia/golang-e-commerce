package apiclient

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"e-commerce/internal/model"
)

// newProductTestClient lance un serveur HTTP de test et renvoie un Client qui
// pointe dessus.
func newProductTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(srv.URL)
}

// testProduct renvoie un produit de référence pour les tests.
func testProduct() model.Product {
	return model.Product{
		ID:          "PDT-TEST01",
		Name:        "Clavier de test",
		Description: "Un clavier pour les tests.",
		Category:    "informatique",
		PriceHT:     5999,
		TVABP:       2000,
		Active:      true,
	}
}

// writeData répond comme l'API : {"message": "...", "data": ...}.
func writeData(t *testing.T, w http.ResponseWriter, data any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"message": "ok", "data": data}); err != nil {
		t.Errorf("encodage de la réponse : %v", err)
	}
}

func TestListAdminProducts(t *testing.T) {
	want := []model.Product{testProduct()}
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/admin/products" {
			t.Errorf("requête = %s %s ; attendu GET /admin/products", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		writeData(t, w, want)
	})

	got, err := c.ListAdminProducts()
	if err != nil {
		t.Fatalf("ListAdminProducts() : %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Errorf("ListAdminProducts() = %+v ; attendu %+v", got, want)
	}
}

func TestListAdminProductsError(t *testing.T) {
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "base indisponible"})
	})

	_, err := c.ListAdminProducts()
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("ListAdminProducts() = %v ; attendu *APIError", err)
	}
	if apiErr.StatusCode != http.StatusInternalServerError {
		t.Errorf("StatusCode = %d ; attendu %d", apiErr.StatusCode, http.StatusInternalServerError)
	}
	if apiErr.Message != "base indisponible" {
		t.Errorf("Message = %q ; attendu %q", apiErr.Message, "base indisponible")
	}
}

func TestAdminProduct(t *testing.T) {
	want := testProduct()
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/admin/products/PDT-TEST01" {
			t.Errorf("requête = %s %s ; attendu GET /admin/products/PDT-TEST01", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		writeData(t, w, want)
	})

	got, err := c.AdminProduct(want.ID)
	if err != nil {
		t.Fatalf("AdminProduct() : %v", err)
	}
	if got != want {
		t.Errorf("AdminProduct() = %+v ; attendu %+v", got, want)
	}
}

func TestCreateProduct(t *testing.T) {
	created := testProduct()
	created.ID = "PDT-NOUVEAU"
	wantPayload := productRequest(testProduct())

	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/admin/products" {
			t.Errorf("requête = %s %s ; attendu POST /admin/products", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		var got model.ProductRequest
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("décodage du corps : %v", err)
			http.Error(w, "corps invalide", http.StatusBadRequest)
			return
		}
		if got.Name != wantPayload.Name || got.Category != wantPayload.Category ||
			got.PriceHT != wantPayload.PriceHT || got.TVABP == nil || *got.TVABP != *wantPayload.TVABP ||
			got.Active == nil || *got.Active != *wantPayload.Active {
			t.Errorf("corps = %+v ; attendu %+v", got, wantPayload)
		}
		w.WriteHeader(http.StatusCreated)
		writeData(t, w, created)
	})

	got, err := c.CreateProduct(testProduct())
	if err != nil {
		t.Fatalf("CreateProduct() : %v", err)
	}
	if got != created {
		t.Errorf("CreateProduct() = %+v ; attendu %+v", got, created)
	}
}

func TestUpdateProduct(t *testing.T) {
	updated := testProduct()
	updated.Name = "Clavier modifié"
	updated.Active = false

	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/admin/products/PDT-TEST01" {
			t.Errorf("requête = %s %s ; attendu PUT /admin/products/PDT-TEST01", r.Method, r.URL.Path)
			http.Error(w, "requête inattendue", http.StatusBadRequest)
			return
		}
		var got model.ProductRequest
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("décodage du corps : %v", err)
			http.Error(w, "corps invalide", http.StatusBadRequest)
			return
		}
		if got.Name != updated.Name || got.Active == nil || *got.Active {
			t.Errorf("corps = %+v ; attendu le nom modifié et active=false", got)
		}
		writeData(t, w, updated)
	})

	got, err := c.UpdateProduct(updated)
	if err != nil {
		t.Fatalf("UpdateProduct() : %v", err)
	}
	if got != updated {
		t.Errorf("UpdateProduct() = %+v ; attendu %+v", got, updated)
	}
}

func TestDeleteProduct(t *testing.T) {
	tests := []struct {
		name     string
		archived bool
	}{
		{"produit désindexé", true},
		{"produit supprimé", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodDelete || r.URL.Path != "/admin/products/PDT-TEST01" {
					t.Errorf("requête = %s %s ; attendu DELETE /admin/products/PDT-TEST01", r.Method, r.URL.Path)
					http.Error(w, "requête inattendue", http.StatusBadRequest)
					return
				}
				writeData(t, w, map[string]bool{"archived": tt.archived})
			})

			got, err := c.DeleteProduct("PDT-TEST01")
			if err != nil {
				t.Fatalf("DeleteProduct() : %v", err)
			}
			if got != tt.archived {
				t.Errorf("archived = %t ; attendu %t", got, tt.archived)
			}
		})
	}
}

func TestDeleteProductError(t *testing.T) {
	c := newProductTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "produit introuvable"})
	})

	archived, err := c.DeleteProduct("PDT-ABSENT")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("DeleteProduct() = %v ; attendu *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d ; attendu %d", apiErr.StatusCode, http.StatusNotFound)
	}
	if archived {
		t.Error("archived = true ; attendu false en cas d'erreur")
	}
}
