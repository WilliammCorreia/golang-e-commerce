package model

import "testing"

func TestPriceTTC(t *testing.T) {
	tests := []struct {
		name     string
		priceHT  int64
		tvaBP    int64
		expected int64
	}{
		{"TVA 20 %", 1000, 2000, 1200},
		{"TVA 5,5 %", 450, 550, 475},
		{"arrondi vers le haut", 5999, 2000, 7199},         // 7198,8 donne 7199
		{"arrondi vers le bas", 349, 550, 368},             // 368,195 donne 368
		{"demi-centime arrondi au-dessus", 125, 1000, 138}, // 137,5 donne 138
		{"sans TVA", 1299, 0, 1299},
		{"produit gratuit", 0, 2000, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PriceTTC(tt.priceHT, tt.tvaBP); got != tt.expected {
				t.Errorf("PriceTTC(%d, %d) = %d ; attendu %d", tt.priceHT, tt.tvaBP, got, tt.expected)
			}
		})
	}
}
