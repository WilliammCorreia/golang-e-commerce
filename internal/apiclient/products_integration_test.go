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

// TestAdminProductsEndToEnd vérifie le contrat entre le client HTTP et le vrai
// routeur : mêmes routes, mêmes corps JSON, mêmes codes HTTP. Le client porte
// le jeton d'un administrateur, car les routes /admin exigent ce rôle.
func TestAdminProductsEndToEnd(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open() : %v", err)
	}
	t.Cleanup(func() { st.Close() })

	admin, err := st.CreateUserByAdmin("admin@example.com", "hash-de-test", true)
	if err != nil {
		t.Fatalf("CreateUserByAdmin() : %v", err)
	}
	const token = "jeton-admin-de-test"
	if err := st.CreateSession(admin.ID, token); err != nil {
		t.Fatalf("CreateSession() : %v", err)
	}

	srv := httptest.NewServer(api.NewRouter(st, mailer.LogMailer{}))
	t.Cleanup(srv.Close)
	c := New(srv.URL)
	c.SetToken(token)

	created, err := c.CreateProduct(model.Product{
		Name:        "Clavier",
		Description: "Un clavier.",
		Category:    "informatique",
		PriceHT:     5999,
		TVABP:       2000,
		Active:      true,
	})
	if err != nil {
		t.Fatalf("CreateProduct() : %v", err)
	}
	if created.ID == "" {
		t.Fatal("CreateProduct() a renvoyé une référence vide")
	}
	if !created.Active || created.TVABP != 2000 {
		t.Errorf("produit créé = %+v ; attendu actif et TVA 2000", created)
	}

	listed, err := c.ListAdminProducts()
	if err != nil {
		t.Fatalf("ListAdminProducts() : %v", err)
	}
	if len(listed) != 1 || listed[0] != created {
		t.Errorf("ListAdminProducts() = %+v ; attendu [%+v]", listed, created)
	}

	got, err := c.AdminProduct(created.ID)
	if err != nil {
		t.Fatalf("AdminProduct() : %v", err)
	}
	if got != created {
		t.Errorf("AdminProduct() = %+v ; attendu %+v", got, created)
	}

	updated := created
	updated.Name = "Clavier modifié"
	updated.PriceHT = 1234
	updated.Active = false
	gotUpdated, err := c.UpdateProduct(updated)
	if err != nil {
		t.Fatalf("UpdateProduct() : %v", err)
	}
	if gotUpdated != updated {
		t.Errorf("UpdateProduct() = %+v ; attendu %+v", gotUpdated, updated)
	}

	archived, err := c.DeleteProduct(created.ID)
	if err != nil {
		t.Fatalf("DeleteProduct() : %v", err)
	}
	if archived {
		t.Error("archived = true ; attendu false, le produit n'est référencé nulle part")
	}

	_, err = c.AdminProduct(created.ID)
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("AdminProduct() après suppression = %v ; attendu *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d ; attendu %d", apiErr.StatusCode, http.StatusNotFound)
	}
}
