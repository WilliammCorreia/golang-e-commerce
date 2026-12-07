package model

import "testing"

// TestOrderStatusLabel vérifie la traduction française de chaque statut.
func TestOrderStatusLabel(t *testing.T) {
	tests := []struct {
		name     string
		status   OrderStatus
		expected string
	}{
		{"en attente", StatusPending, "en attente"},
		{"payée", StatusPaid, "payée"},
		{"en livraison", StatusShipping, "en cours de livraison"},
		{"livrée", StatusDelivered, "livrée"},
		{"annulée", StatusCancelled, "annulée"},
		{"statut inconnu affiché tel quel", OrderStatus("lost"), "lost"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.Label(); got != tt.expected {
				t.Errorf("Label() = %q ; attendu %q", got, tt.expected)
			}
		})
	}
}

// TestOrderStatusValid vérifie qu'on accepte les cinq statuts et rien d'autre.
func TestOrderStatusValid(t *testing.T) {
	tests := []struct {
		name     string
		status   OrderStatus
		expected bool
	}{
		{"pending", StatusPending, true},
		{"paid", StatusPaid, true},
		{"shipping", StatusShipping, true},
		{"delivered", StatusDelivered, true},
		{"cancelled", StatusCancelled, true},
		{"vide", OrderStatus(""), false},
		{"inventé", OrderStatus("lost"), false},
		{"en français", OrderStatus("payée"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.Valid(); got != tt.expected {
				t.Errorf("Valid(%q) = %t ; attendu %t", tt.status, got, tt.expected)
			}
		})
	}
}

// TestOrderTotal vérifie la somme prix × quantité, en centimes.
func TestOrderTotal(t *testing.T) {
	tests := []struct {
		name     string
		items    []OrderItem
		expected int64
	}{
		{"commande vide", nil, 0},
		{"une ligne", []OrderItem{{UnitPriceTTC: 1299, Quantity: 1}}, 1299},
		{"quantité 3", []OrderItem{{UnitPriceTTC: 1000, Quantity: 3}}, 3000},
		{"deux lignes", []OrderItem{
			{UnitPriceTTC: 1299, Quantity: 2},
			{UnitPriceTTC: 550, Quantity: 1},
		}, 3148},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Order{Items: tt.items}
			if got := o.Total(); got != tt.expected {
				t.Errorf("Total() = %d ; attendu %d", got, tt.expected)
			}
		})
	}
}
