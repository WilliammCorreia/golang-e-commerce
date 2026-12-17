package model

import "testing"

// TestProductPriceTTC vérifie que le produit utilise bien le calcul TTC
// commun, avec les prix du jeu de données de démonstration.
func TestProductPriceTTC(t *testing.T) {
	tests := []struct {
		name     string
		priceHT  int64
		tvaBP    int64
		expected int64
	}{
		{"clavier à 20 %", 5999, 2000, 7199},
		{"souris à 20 %", 2999, 2000, 3599},
		{"thé à 5,5 %", 450, 550, 475},
		{"cahier à 5,5 %", 349, 550, 368},
		{"TVA nulle", 1000, 0, 1000},
		{"prix nul", 0, 2000, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Product{PriceHT: tt.priceHT, TVABP: tt.tvaBP}
			if got := p.PriceTTC(); got != tt.expected {
				t.Errorf("PriceTTC() = %d ; attendu %d", got, tt.expected)
			}
		})
	}
}
