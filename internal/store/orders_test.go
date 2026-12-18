package store

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"e-commerce/internal/model"
)

// newSeededStore ouvre une base neuve dans un dossier temporaire (supprimé à
// la fin du test), remplie avec le seed de Vincent.
func newSeededStore(t *testing.T) *Store {
	t.Helper() // en cas d'échec, Go montre la ligne du test, pas celle-ci
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	t.Cleanup(func() { s.Close() }) // appelé automatiquement à la fin du test
	if err := s.Seed(); err != nil {
		t.Fatalf("Seed : %v", err)
	}
	return s
}

// userID retrouve l'id SQL d'un compte du seed à partir de son email.
func userID(t *testing.T, s *Store, email string) int64 {
	t.Helper()
	var id int64
	if err := s.db.QueryRow(`SELECT id FROM users WHERE email = ?`, email).Scan(&id); err != nil {
		t.Fatalf("id de %s : %v", email, err)
	}
	return id
}

func TestListOrdersByUser(t *testing.T) {
	s := newSeededStore(t)

	tests := []struct {
		name  string
		email string
		refs  []string // références attendues, dans l'ordre
	}{
		{"alice : deux commandes, la plus récente d'abord", "alice@example.com", []string{"CMD-ALICE2", "CMD-ALICE1"}},
		{"bruno : une commande", "bruno@example.com", []string{"CMD-BRUNO1"}},
		{"charlie : aucune commande", "charlie@example.com", []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orders, err := s.ListOrdersByUser(userID(t, s, tt.email))
			if err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if orders == nil {
				t.Fatal("liste nil : le JSON serait null au lieu de []")
			}
			if len(orders) != len(tt.refs) {
				t.Fatalf("%d commandes ; attendu %d", len(orders), len(tt.refs))
			}
			for i, ref := range tt.refs {
				if orders[i].ID != ref {
					t.Errorf("commande %d = %s ; attendu %s", i, orders[i].ID, ref)
				}
			}
		})
	}
}

func TestGetOrderForUser(t *testing.T) {
	s := newSeededStore(t)
	alice := userID(t, s, "alice@example.com")
	bruno := userID(t, s, "bruno@example.com")

	t.Run("commande payée complète", func(t *testing.T) {
		o, err := s.GetOrderForUser("CMD-ALICE1", alice)
		if err != nil {
			t.Fatalf("erreur inattendue : %v", err)
		}
		if o.Status != model.StatusPaid || o.CardLast4 != "4242" || o.UserEmail != "alice@example.com" {
			t.Errorf("commande lue = %+v", o)
		}
		if len(o.Items) != 2 || o.Total() != 14397 { // 7199 + 2 × 3599
			t.Errorf("%d lignes, total %d ; attendu 2 lignes, total 14397", len(o.Items), o.Total())
		}
		if o.CreatedAt.IsZero() {
			t.Error("date de création non lue")
		}
	})

	t.Run("commande annulée avec sa raison", func(t *testing.T) {
		o, err := s.GetOrderForUser("CMD-ALICE2", alice)
		if err != nil {
			t.Fatalf("erreur inattendue : %v", err)
		}
		if o.Status != model.StatusCancelled || o.CancelReason != "Rupture de stock" || o.CardLast4 != "" {
			t.Errorf("commande lue = %+v", o)
		}
	})

	// Cas d'erreur, en table : tous doivent donner ErrOrderNotFound.
	errorTests := []struct {
		name      string
		reference string
		userID    int64
	}{
		{"commande d'un autre client", "CMD-ALICE1", bruno},
		{"référence inconnue", "CMD-XXXXXX", alice},
	}
	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.GetOrderForUser(tt.reference, tt.userID)
			if !errors.Is(err, ErrOrderNotFound) {
				t.Errorf("erreur = %v ; attendu ErrOrderNotFound", err)
			}
		})
	}
}

func TestListAllOrdersAndGetOrder(t *testing.T) {
	s := newSeededStore(t)

	orders, err := s.ListAllOrders()
	if err != nil {
		t.Fatalf("ListAllOrders : %v", err)
	}
	if len(orders) != 3 {
		t.Errorf("%d commandes ; attendu 3", len(orders))
	}

	// L'admin lit la commande de Bruno sans être Bruno.
	o, err := s.GetOrder("CMD-BRUNO1")
	if err != nil || o.Status != model.StatusPending {
		t.Errorf("GetOrder = %+v, %v ; attendu la commande en attente de Bruno", o, err)
	}
	if _, err := s.GetOrder("CMD-XXXXXX"); !errors.Is(err, ErrOrderNotFound) {
		t.Errorf("erreur = %v ; attendu ErrOrderNotFound", err)
	}
}

func TestPayCart(t *testing.T) {
	s := newSeededStore(t)
	bruno := userID(t, s, "bruno@example.com")

	o, err := s.PayCart(bruno, "4242", "12/27")
	if err != nil {
		t.Fatalf("PayCart : %v", err)
	}
	if o.Status != model.StatusPaid || o.CardLast4 != "4242" || len(o.Items) != 2 {
		t.Errorf("commande créée = %+v", o)
	}
	if o.Total() != 39598 { // écran 29999 + casque 9599, prix TTC figés
		t.Errorf("total = %d ; attendu 39598", o.Total())
	}

	// Le panier est vidé : un deuxième paiement doit être refusé.
	if _, err := s.PayCart(bruno, "4242", "12/27"); !errors.Is(err, ErrCartEmpty) {
		t.Errorf("deuxième paiement : erreur = %v ; attendu ErrCartEmpty", err)
	}

	// Alice a un panier vide, Charlie n'en a pas du tout.
	for _, email := range []string{"alice@example.com", "charlie@example.com"} {
		if _, err := s.PayCart(userID(t, s, email), "4242", "12/27"); !errors.Is(err, ErrCartEmpty) {
			t.Errorf("%s : erreur = %v ; attendu ErrCartEmpty", email, err)
		}
	}
}

func TestUpdateOrderStatus(t *testing.T) {
	s := newSeededStore(t)

	tests := []struct {
		name      string
		reference string
		status    model.OrderStatus
		reason    string
		expected  error
	}{
		{"passage en livraison", "CMD-ALICE1", model.StatusShipping, "", nil},
		{"annulation avec raison", "CMD-BRUNO1", model.StatusCancelled, "Client injoignable", nil},
		{"annulation sans raison", "CMD-BRUNO1", model.StatusCancelled, "  ", ErrCancelReasonRequired},
		{"statut inventé", "CMD-ALICE1", model.OrderStatus("lost"), "", ErrInvalidStatus},
		{"commande inconnue", "CMD-XXXXXX", model.StatusDelivered, "", ErrOrderNotFound},
		{"une commande annulée repart : la raison s'efface", "CMD-ALICE2", model.StatusPaid, "", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.UpdateOrderStatus(tt.reference, tt.status, tt.reason)
			if !errors.Is(err, tt.expected) {
				t.Fatalf("erreur = %v ; attendu %v", err, tt.expected)
			}
			if tt.expected != nil {
				return
			}
			o, err := s.GetOrder(tt.reference)
			if err != nil {
				t.Fatalf("GetOrder : %v", err)
			}
			if o.Status != tt.status || o.CancelReason != strings.TrimSpace(tt.reason) {
				t.Errorf("commande relue = %s / %q ; attendu %s / %q", o.Status, o.CancelReason, tt.status, tt.reason)
			}
		})
	}
}

func TestPayCartProduitDesindexe(t *testing.T) {
	s := newSeededStore(t)
	bruno := userID(t, s, "bruno@example.com")
	if _, err := s.db.Exec(`UPDATE products SET active = 0 WHERE reference = 'PDT-CASQUE'`); err != nil {
		t.Fatal(err)
	}

	if _, err := s.PayCart(bruno, "4242", "12/27"); !errors.Is(err, ErrProductInactive) {
		t.Fatalf("erreur = %v ; attendu ErrProductInactive", err)
	}
	// Le paiement a échoué : le panier doit être intact.
	cart, err := s.CartByUser(bruno)
	if err != nil || len(cart.Items) != 2 {
		t.Errorf("panier après échec = %+v, %v ; attendu 2 lignes", cart, err)
	}
}

func TestCreateOrderForUser(t *testing.T) {
	s := newSeededStore(t)

	t.Run("commande en attente, doublons regroupés", func(t *testing.T) {
		o, err := s.CreateOrderForUser("charlie@example.com", []model.CartItemRequest{
			{ProductID: "PDT-CLAVIE", Quantity: 1},
			{ProductID: "pdt-souris", Quantity: 1},
			{ProductID: "PDT-CLAVIE", Quantity: 2},
		})
		if err != nil {
			t.Fatalf("erreur inattendue : %v", err)
		}
		if o.Status != model.StatusPending || o.UserEmail != "charlie@example.com" || o.CardLast4 != "" {
			t.Errorf("commande créée = %+v", o)
		}
		if len(o.Items) != 2 || o.Total() != 3*7199+3599 {
			t.Errorf("%d lignes, total %d ; attendu 2 lignes, total %d", len(o.Items), o.Total(), 3*7199+3599)
		}
	})

	errorTests := []struct {
		name     string
		email    string
		items    []model.CartItemRequest
		expected error
	}{
		{"client inconnu", "personne@example.com", []model.CartItemRequest{{ProductID: "PDT-CLAVIE", Quantity: 1}}, ErrUserNotFound},
		{"aucun produit", "alice@example.com", nil, ErrCartEmpty},
		{"produit inconnu", "alice@example.com", []model.CartItemRequest{{ProductID: "PDT-XXXXXX", Quantity: 1}}, ErrProductNotFound},
		{"quantité nulle", "alice@example.com", []model.CartItemRequest{{ProductID: "PDT-CLAVIE", Quantity: 0}}, ErrInvalidQuantity},
	}
	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := s.CreateOrderForUser(tt.email, tt.items); !errors.Is(err, tt.expected) {
				t.Errorf("erreur = %v ; attendu %v", err, tt.expected)
			}
		})
	}

	// Une commande ratée ne doit rien laisser en base.
	orders, err := s.ListAllOrders()
	if err != nil || len(orders) != 4 {
		t.Errorf("%d commandes, %v ; attendu 3 du seed plus 1 créée", len(orders), err)
	}
}
