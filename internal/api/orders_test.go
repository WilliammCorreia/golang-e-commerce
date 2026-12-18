package api

import (
	"net/http"
	"path/filepath"
	"testing"

	"e-commerce/internal/mailer"
	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// newOrderRouter ouvre une base remplie par le seed et donne un jeton par compte.
func newOrderRouter(t *testing.T) (http.Handler, *store.Store, map[string]string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open() : %v", err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.Seed(); err != nil {
		t.Fatalf("Seed() : %v", err)
	}

	tokens := map[string]string{}
	for _, email := range []string{"admin@boutique.fr", "alice@example.com", "bruno@example.com"} {
		user, err := st.UserByEmail(email)
		if err != nil {
			t.Fatalf("UserByEmail(%s) : %v", email, err)
		}
		token := "jeton-" + email
		if err := st.CreateSession(user.ID, token); err != nil {
			t.Fatalf("CreateSession() : %v", err)
		}
		tokens[email] = token
	}
	return NewRouter(st, mailer.LogMailer{}), st, tokens
}

func TestOrdersAccess(t *testing.T) {
	h, _, tokens := newOrderRouter(t)
	alice := tokens["alice@example.com"]

	tests := []struct {
		name     string
		token    string
		method   string
		path     string
		expected int
	}{
		{"liste sans connexion", "", http.MethodGet, "/orders", http.StatusUnauthorized},
		{"paiement sans connexion", "", http.MethodPost, "/orders", http.StatusUnauthorized},
		{"admin par un client", alice, http.MethodGet, "/admin/orders", http.StatusForbidden},
		{"création admin par un client", alice, http.MethodPost, "/admin/orders", http.StatusForbidden},
		{"commande d'un autre client", alice, http.MethodGet, "/orders/CMD-BRUNO1", http.StatusNotFound},
		{"commande inconnue", alice, http.MethodGet, "/orders/CMD-XXXXXX", http.StatusNotFound},
		{"sa propre commande", alice, http.MethodGet, "/orders/CMD-ALICE1", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveAs(t, h, tt.token, tt.method, tt.path, "")
			if rec.Code != tt.expected {
				t.Errorf("code = %d ; attendu %d (%s)", rec.Code, tt.expected, rec.Body.String())
			}
		})
	}
}

func TestListOrders(t *testing.T) {
	h, _, tokens := newOrderRouter(t)

	rec := serveAs(t, h, tokens["alice@example.com"], http.MethodGet, "/orders", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu 200 (%s)", rec.Code, rec.Body.String())
	}
	var orders []model.Order
	decodeData(t, rec, &orders)
	if len(orders) != 2 || orders[0].ID != "CMD-ALICE2" {
		t.Errorf("commandes = %+v ; attendu les deux d'Alice", orders)
	}
}

func TestPayCart(t *testing.T) {
	h, _, tokens := newOrderRouter(t)
	bruno := tokens["bruno@example.com"]

	tests := []struct {
		name     string
		body     string
		expected int
		message  string
	}{
		{"corps illisible", `{`, http.StatusBadRequest, "corps de requête invalide"},
		{"numéro faux", `{"number":"4242424242424241","expiry":"12/30","cvc":"123"}`, http.StatusBadRequest, model.ErrCardNumber.Error()},
		{"carte expirée", `{"number":"4242424242424242","expiry":"01/20","cvc":"123"}`, http.StatusBadRequest, model.ErrCardExpired.Error()},
		{"CVC trop court", `{"number":"4242424242424242","expiry":"12/30","cvc":"12"}`, http.StatusBadRequest, model.ErrCardCVC.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveAs(t, h, bruno, http.MethodPost, "/orders", tt.body)
			if rec.Code != tt.expected {
				t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, tt.expected, rec.Body.String())
			}
			if msg := decodeError(t, rec); msg != tt.message {
				t.Errorf("message = %q ; attendu %q", msg, tt.message)
			}
		})
	}

	t.Run("paiement accepté", func(t *testing.T) {
		rec := serveAs(t, h, bruno, http.MethodPost, "/orders", `{"number":"4242 4242 4242 4242","expiry":"12/30","cvc":"123"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("code = %d ; attendu 201 (%s)", rec.Code, rec.Body.String())
		}
		var order model.Order
		decodeData(t, rec, &order)
		if order.Status != model.StatusPaid || order.CardLast4 != "4242" || order.Total() != 39598 {
			t.Errorf("commande = %+v", order)
		}
	})

	t.Run("panier déjà payé donc vide", func(t *testing.T) {
		rec := serveAs(t, h, bruno, http.MethodPost, "/orders", `{"number":"4242424242424242","expiry":"12/30","cvc":"123"}`)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("code = %d ; attendu 400 (%s)", rec.Code, rec.Body.String())
		}
	})
}

func TestAdminUpdateOrderStatus(t *testing.T) {
	h, _, tokens := newOrderRouter(t)
	admin := tokens["admin@boutique.fr"]

	tests := []struct {
		name     string
		path     string
		body     string
		expected int
	}{
		{"livraison", "/admin/orders/CMD-ALICE1/status", `{"status":"shipping"}`, http.StatusOK},
		{"annulation sans raison", "/admin/orders/CMD-BRUNO1/status", `{"status":"cancelled"}`, http.StatusBadRequest},
		{"statut inventé", "/admin/orders/CMD-BRUNO1/status", `{"status":"lost"}`, http.StatusBadRequest},
		{"commande inconnue", "/admin/orders/CMD-XXXXXX/status", `{"status":"paid"}`, http.StatusNotFound},
		{"annulation avec raison", "/admin/orders/CMD-BRUNO1/status", `{"status":"cancelled","reason":"Client injoignable"}`, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveAs(t, h, admin, http.MethodPatch, tt.path, tt.body)
			if rec.Code != tt.expected {
				t.Errorf("code = %d ; attendu %d (%s)", rec.Code, tt.expected, rec.Body.String())
			}
		})
	}
}

func TestAdminCreateOrder(t *testing.T) {
	h, _, tokens := newOrderRouter(t)
	admin := tokens["admin@boutique.fr"]

	tests := []struct {
		name     string
		body     string
		expected int
	}{
		{"client inconnu", `{"user_email":"personne@example.com","items":[{"product_id":"PDT-CLAVIE","quantity":1}]}`, http.StatusNotFound},
		{"produit inconnu", `{"user_email":"alice@example.com","items":[{"product_id":"PDT-XXXXXX","quantity":1}]}`, http.StatusNotFound},
		{"aucun produit", `{"user_email":"alice@example.com","items":[]}`, http.StatusBadRequest},
		{"commande créée", `{"user_email":"alice@example.com","items":[{"product_id":"PDT-CLAVIE","quantity":2}]}`, http.StatusCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serveAs(t, h, admin, http.MethodPost, "/admin/orders", tt.body)
			if rec.Code != tt.expected {
				t.Errorf("code = %d ; attendu %d (%s)", rec.Code, tt.expected, rec.Body.String())
			}
		})
	}
}
