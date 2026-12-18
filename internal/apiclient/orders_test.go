package apiclient

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"e-commerce/internal/model"
)

// received garde ce que le faux serveur a reçu.
type received struct {
	method, path, auth, body string
}

// fakeAPI lance un faux serveur qui note la requête et répond status et response.
// httptest le ferme tout seul à la fin du test.
func fakeAPI(t *testing.T, status int, response string) (*Client, *received) {
	t.Helper()
	got := &received{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*got = received{r.Method, r.URL.Path, r.Header.Get("Authorization"), string(body)}
		w.WriteHeader(status)
		io.WriteString(w, response)
	}))
	t.Cleanup(srv.Close)

	c := New(srv.URL)
	c.SetToken("jeton-test")
	return c, got
}

// TestOrderRoutes vérifie que chaque méthode appelle la bonne route avec le bon corps.
func TestOrderRoutes(t *testing.T) {
	card := model.Card{Number: "4242424242424242", Expiry: "12/27", CVC: "123"}

	tests := []struct {
		name     string
		response string
		call     func(c *Client) error
		method   string
		path     string
		body     string
	}{
		{"mes commandes", `{"data": []}`,
			func(c *Client) error { _, err := c.ListOrders(); return err },
			"GET", "/orders", ""},
		{"une commande", `{"data": {}}`,
			func(c *Client) error { _, err := c.GetOrder("CMD-ALICE1"); return err },
			"GET", "/orders/CMD-ALICE1", ""},
		{"paiement", `{"data": {}}`,
			func(c *Client) error { _, err := c.PayCart(card); return err },
			"POST", "/orders", `{"number":"4242424242424242","expiry":"12/27","cvc":"123"}`},
		{"toutes les commandes (admin)", `{"data": []}`,
			func(c *Client) error { _, err := c.AdminListOrders(); return err },
			"GET", "/admin/orders", ""},
		{"changement de statut (admin)", `{"data": {}}`,
			func(c *Client) error {
				_, err := c.AdminUpdateOrderStatus("CMD-BRUNO1", model.StatusCancelled, "Rupture de stock")
				return err
			},
			"PATCH", "/admin/orders/CMD-BRUNO1/status", `{"status":"cancelled","reason":"Rupture de stock"}`},
		{"création de commande (admin)", `{"data": {}}`,
			func(c *Client) error {
				req := model.AdminOrderRequest{UserEmail: "alice@example.com", Items: []model.CartItemRequest{{ProductID: "PDT-CLAVIE", Quantity: 2}}}
				_, err := c.AdminCreateOrder(req)
				return err
			},
			"POST", "/admin/orders", `{"user_email":"alice@example.com","items":[{"product_id":"PDT-CLAVIE","quantity":2}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := fakeAPI(t, http.StatusOK, tt.response)
			if err := tt.call(c); err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if got.method != tt.method || got.path != tt.path || got.body != tt.body {
				t.Errorf("requête = %s %s %s ; attendu %s %s %s", got.method, got.path, got.body, tt.method, tt.path, tt.body)
			}
			if got.auth != "Bearer jeton-test" {
				t.Errorf("en-tête Authorization = %q", got.auth)
			}
		})
	}
}

// TestGetOrderDecodes vérifie que le JSON de l'API remplit bien la commande.
func TestGetOrderDecodes(t *testing.T) {
	c, _ := fakeAPI(t, http.StatusOK, `{"message": "détail de la commande", "data": {
		"id": "CMD-ALICE1", "status": "paid", "card_last4": "4242",
		"items": [{"product_id": "PDT-SOURIS", "name": "Souris", "unit_price_ttc": 3599, "quantity": 2}],
		"created_at": "2026-11-30T10:00:00Z"}}`)

	o, err := c.GetOrder("CMD-ALICE1")
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	if o.ID != "CMD-ALICE1" || o.Status != model.StatusPaid || o.CardLast4 != "4242" || o.Total() != 7198 {
		t.Errorf("commande lue = %+v", o)
	}
}

// TestGetOrderNotFound vérifie qu'un 404 de l'API devient une *APIError.
func TestGetOrderNotFound(t *testing.T) {
	c, _ := fakeAPI(t, http.StatusNotFound, `{"error": "commande introuvable"}`)

	_, err := c.GetOrder("CMD-XXXXXX")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("erreur = %v ; attendu une *APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound || apiErr.Message != "commande introuvable" {
		t.Errorf("APIError = %+v", apiErr)
	}
}
