package model

import "testing"

// TestCartItemTotal vérifie le prix TTC d'une ligne : prix unitaire × quantité.
func TestCartItemTotal(t *testing.T) {
	tests := []struct {
		name     string
		unitTTC  int64
		quantity int
		expected int64
	}{
		{"un exemplaire", 7199, 1, 7199},
		{"trois exemplaires", 7199, 3, 21597},
		{"quantité nulle", 7199, 0, 0},
		{"produit gratuit", 0, 5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			it := CartItem{UnitPriceTTC: tt.unitTTC, Quantity: tt.quantity}
			if got := it.Total(); got != tt.expected {
				t.Errorf("Total() = %d ; attendu %d", got, tt.expected)
			}
		})
	}
}

// TestCartTotal vérifie que le total du panier additionne les lignes TTC,
// sans frais de livraison.
func TestCartTotal(t *testing.T) {
	cart := Cart{Items: []CartItem{
		{UnitPriceTTC: 29999, Quantity: 1}, // écran
		{UnitPriceTTC: 9599, Quantity: 1},  // casque
		{UnitPriceTTC: 475, Quantity: 2},   // deux thés
	}}

	want := int64(29999 + 9599 + 475*2)
	if got := cart.Total(); got != want {
		t.Errorf("Total() = %d ; attendu %d", got, want)
	}
}

func TestCartTotalEmpty(t *testing.T) {
	if got := (Cart{}).Total(); got != 0 {
		t.Errorf("Total() = %d ; attendu 0 pour un panier vide", got)
	}
}
