package store

import (
	"errors"
	"strings"
	"testing"

	"e-commerce/internal/model"
)

// TestCartByUser lit les paniers du seed : celui d'alice est vide, celui de
// bruno contient deux produits avec leur prix TTC.
func TestCartByUser(t *testing.T) {
	s := newSeededStore(t)

	t.Run("panier vide", func(t *testing.T) {
		cart, err := s.CartByUser(userID(t, s, "alice@example.com"))
		if err != nil {
			t.Fatalf("CartByUser() : %v", err)
		}
		if cart.ID != "BSK-ALICE1" {
			t.Errorf("référence = %q ; attendu BSK-ALICE1", cart.ID)
		}
		if cart.Items == nil {
			t.Error("Items = nil ; attendu une slice vide pour le JSON")
		}
		if len(cart.Items) != 0 || cart.Total() != 0 {
			t.Errorf("panier = %+v ; attendu vide", cart)
		}
	})

	t.Run("panier de bruno", func(t *testing.T) {
		cart, err := s.CartByUser(userID(t, s, "bruno@example.com"))
		if err != nil {
			t.Fatalf("CartByUser() : %v", err)
		}
		if cart.ID != "BSK-BRUNO1" {
			t.Errorf("référence = %q ; attendu BSK-BRUNO1", cart.ID)
		}
		want := []model.CartItem{
			{ProductID: "PDT-CASQUE", Name: "Casque Bluetooth", UnitPriceTTC: 9599, Quantity: 1, Available: true},
			{ProductID: "PDT-ECRAN1", Name: "Écran 27 pouces QHD", UnitPriceTTC: 29999, Quantity: 1, Available: true},
		}
		if len(cart.Items) != len(want) {
			t.Fatalf("lignes = %+v ; attendu %+v", cart.Items, want)
		}
		for i := range want {
			if cart.Items[i] != want[i] {
				t.Errorf("ligne %d = %+v ; attendu %+v", i, cart.Items[i], want[i])
			}
		}
		if got := cart.Total(); got != 9599+29999 {
			t.Errorf("Total() = %d ; attendu %d", got, 9599+29999)
		}
	})
}

// TestCartByUserCreeLePanier : un client sans panier en reçoit un, avec une
// référence BSK-, et le même à chaque lecture (pas de doublon).
func TestCartByUserCreeLePanier(t *testing.T) {
	s := newSeededStore(t)
	charlie := userID(t, s, "charlie@example.com")

	first, err := s.CartByUser(charlie)
	if err != nil {
		t.Fatalf("CartByUser() : %v", err)
	}
	if !strings.HasPrefix(first.ID, "BSK-") || len(first.ID) != len("BSK-")+6 {
		t.Errorf("référence = %q ; attendu BSK-XXXXXX", first.ID)
	}
	if len(first.Items) != 0 {
		t.Errorf("panier = %+v ; attendu vide", first)
	}

	second, err := s.CartByUser(charlie)
	if err != nil {
		t.Fatalf("second CartByUser() : %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("référence = %q puis %q ; attendu la même", first.ID, second.ID)
	}
}

func TestAddCartItem(t *testing.T) {
	s := newSeededStore(t)
	alice := userID(t, s, "alice@example.com")

	t.Run("ajout puis accumulation", func(t *testing.T) {
		// Le thé est à 4,50 € HT et 5,5 % de TVA : 4,75 € TTC.
		if err := s.AddCartItem(alice, "PDT-THE001", 2); err != nil {
			t.Fatalf("AddCartItem() : %v", err)
		}
		if err := s.AddCartItem(alice, "PDT-THE001", 1); err != nil {
			t.Fatalf("second AddCartItem() : %v", err)
		}
		if err := s.AddCartItem(alice, "PDT-CAHIER", 1); err != nil {
			t.Fatalf("AddCartItem() d'un autre produit : %v", err)
		}

		cart, err := s.CartByUser(alice)
		if err != nil {
			t.Fatalf("CartByUser() : %v", err)
		}
		want := []model.CartItem{
			{ProductID: "PDT-CAHIER", Name: "Cahier A5 ligné", UnitPriceTTC: 368, Quantity: 1, Available: true},
			{ProductID: "PDT-THE001", Name: "Thé vert bio 100 g", UnitPriceTTC: 475, Quantity: 3, Available: true},
		}
		if len(cart.Items) != len(want) {
			t.Fatalf("lignes = %+v ; attendu %+v", cart.Items, want)
		}
		for i := range want {
			if cart.Items[i] != want[i] {
				t.Errorf("ligne %d = %+v ; attendu %+v", i, cart.Items[i], want[i])
			}
		}
		if cart.ID != "BSK-ALICE1" {
			t.Errorf("référence = %q ; le panier existant devait être réutilisé", cart.ID)
		}
	})

	t.Run("premier ajout : le panier est créé", func(t *testing.T) {
		charlie := userID(t, s, "charlie@example.com")
		if err := s.AddCartItem(charlie, "PDT-SOURIS", 1); err != nil {
			t.Fatalf("AddCartItem() : %v", err)
		}
		cart, err := s.CartByUser(charlie)
		if err != nil {
			t.Fatalf("CartByUser() : %v", err)
		}
		if !strings.HasPrefix(cart.ID, "BSK-") || len(cart.Items) != 1 || cart.Items[0].ProductID != "PDT-SOURIS" {
			t.Errorf("panier = %+v ; attendu une ligne PDT-SOURIS", cart)
		}
	})

	t.Run("erreurs", func(t *testing.T) {
		bruno := userID(t, s, "bruno@example.com")
		// L'admin retire PDT-CLAVIE du catalogue : il figure dans une commande,
		// il est donc désindexé (active = 0), pas supprimé.
		if archived, err := s.DeleteProduct("PDT-CLAVIE"); err != nil || !archived {
			t.Fatalf("DeleteProduct() = (%t, %v) ; attendu (true, nil)", archived, err)
		}
		tests := []struct {
			name      string
			reference string
			quantity  int
			wantErr   error
		}{
			{"produit inconnu", "PDT-ABSENT", 1, ErrProductNotFound},
			{"produit désindexé", "PDT-CLAVIE", 1, ErrProductInactive},
			{"quantité nulle", "PDT-SOURIS", 0, ErrInvalidQuantity},
			{"quantité négative", "PDT-SOURIS", -2, ErrInvalidQuantity},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				err := s.AddCartItem(bruno, tt.reference, tt.quantity)
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("AddCartItem() = %v ; attendu %v", err, tt.wantErr)
				}
			})
		}

		// Aucune erreur ne doit avoir modifié le panier de bruno.
		cart, err := s.CartByUser(bruno)
		if err != nil {
			t.Fatalf("CartByUser() : %v", err)
		}
		if len(cart.Items) != 2 {
			t.Errorf("lignes = %d ; attendu 2 lignes inchangées", len(cart.Items))
		}
	})
}

func TestSetCartItemQuantity(t *testing.T) {
	s := newSeededStore(t)
	alice := userID(t, s, "alice@example.com")
	if err := s.AddCartItem(alice, "PDT-THE001", 2); err != nil {
		t.Fatalf("AddCartItem() : %v", err)
	}

	if err := s.SetCartItemQuantity(alice, "PDT-THE001", 5); err != nil {
		t.Fatalf("SetCartItemQuantity() : %v", err)
	}
	cart, err := s.CartByUser(alice)
	if err != nil {
		t.Fatalf("CartByUser() : %v", err)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 5 {
		t.Errorf("panier = %+v ; attendu une ligne à 5 exemplaires", cart)
	}

	// Même quantité : la mise à jour réussit, elle ne dit pas « introuvable ».
	if err := s.SetCartItemQuantity(alice, "PDT-THE001", 5); err != nil {
		t.Errorf("SetCartItemQuantity() sans changement : %v", err)
	}

	charlie := userID(t, s, "charlie@example.com") // pas encore de panier
	tests := []struct {
		name      string
		userID    int64
		reference string
		quantity  int
		wantErr   error
	}{
		{"produit inconnu", alice, "PDT-ABSENT", 1, ErrProductNotFound},
		{"produit pas dans le panier", alice, "PDT-CAHIER", 1, ErrCartItemNotFound},
		{"quantité nulle", alice, "PDT-THE001", 0, ErrInvalidQuantity},
		// charlie n'a pas de panier : la référence PDT-CLAVIE existe bien.
		{"client sans panier", charlie, "PDT-CLAVIE", 1, ErrCartItemNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.SetCartItemQuantity(tt.userID, tt.reference, tt.quantity)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("SetCartItemQuantity() = %v ; attendu %v", err, tt.wantErr)
			}
		})
	}

	// Les erreurs n'ont pas touché la ligne d'alice.
	cart, err = s.CartByUser(alice)
	if err != nil {
		t.Fatalf("CartByUser() : %v", err)
	}
	if len(cart.Items) != 1 || cart.Items[0].Quantity != 5 {
		t.Errorf("panier = %+v ; attendu une ligne à 5 exemplaires", cart)
	}
}

func TestRemoveCartItem(t *testing.T) {
	s := newSeededStore(t)
	alice := userID(t, s, "alice@example.com")
	if err := s.AddCartItem(alice, "PDT-THE001", 2); err != nil {
		t.Fatalf("AddCartItem() : %v", err)
	}
	if err := s.AddCartItem(alice, "PDT-CAHIER", 1); err != nil {
		t.Fatalf("second AddCartItem() : %v", err)
	}

	if err := s.RemoveCartItem(alice, "PDT-CAHIER"); err != nil {
		t.Fatalf("RemoveCartItem() : %v", err)
	}
	cart, err := s.CartByUser(alice)
	if err != nil {
		t.Fatalf("CartByUser() : %v", err)
	}
	if len(cart.Items) != 1 || cart.Items[0].ProductID != "PDT-THE001" {
		t.Errorf("panier = %+v ; attendu la seule ligne PDT-THE001", cart)
	}

	// Le dernier produit : le panier reste, vide, avec la même référence.
	if err := s.RemoveCartItem(alice, "PDT-THE001"); err != nil {
		t.Fatalf("RemoveCartItem() du dernier produit : %v", err)
	}
	cart, err = s.CartByUser(alice)
	if err != nil {
		t.Fatalf("CartByUser() : %v", err)
	}
	if cart.ID != "BSK-ALICE1" || len(cart.Items) != 0 {
		t.Errorf("panier = %+v ; attendu BSK-ALICE1 vide", cart)
	}

	charlie := userID(t, s, "charlie@example.com") // pas encore de panier
	tests := []struct {
		name      string
		userID    int64
		reference string
		wantErr   error
	}{
		{"déjà retiré", alice, "PDT-THE001", ErrCartItemNotFound},
		{"produit inconnu", alice, "PDT-ABSENT", ErrProductNotFound},
		{"client sans panier", charlie, "PDT-CLAVIE", ErrCartItemNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := s.RemoveCartItem(tt.userID, tt.reference)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("RemoveCartItem() = %v ; attendu %v", err, tt.wantErr)
			}
		})
	}
}

// TestCartByUserProduitDesindexe : quand l'admin supprime un produit qui est
// dans un panier, il est désindexé : la ligne reste, mais Available passe à
// false pour que l'écran puisse l'afficher « indisponible ».
func TestCartByUserProduitDesindexe(t *testing.T) {
	s := newSeededStore(t)
	bruno := userID(t, s, "bruno@example.com")

	archived, err := s.DeleteProduct("PDT-ECRAN1") // l'écran est dans le panier de bruno
	if err != nil {
		t.Fatalf("DeleteProduct() : %v", err)
	}
	if !archived {
		t.Fatal("archived = false ; attendu true, le produit est dans un panier")
	}

	cart, err := s.CartByUser(bruno)
	if err != nil {
		t.Fatalf("CartByUser() : %v", err)
	}
	if len(cart.Items) != 2 {
		t.Fatalf("lignes = %d ; attendu les 2 lignes conservées", len(cart.Items))
	}
	for _, it := range cart.Items {
		wantAvailable := it.ProductID != "PDT-ECRAN1"
		if it.Available != wantAvailable {
			t.Errorf("%s : Available = %t ; attendu %t", it.ProductID, it.Available, wantAvailable)
		}
	}
}
