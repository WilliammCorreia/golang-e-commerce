package model

import "testing"

// TestProductFilterMatch vérifie les cinq critères de recherche et leur
// combinaison sur trois produits du jeu de démonstration.
func TestProductFilterMatch(t *testing.T) {
	clavier := Product{
		ID: "PDT-CLAVIE", Name: "Clavier mécanique",
		Description: "Clavier compact à switches rouges, disposition AZERTY.",
		Category:    "informatique", PriceHT: 5999, TVABP: 2000, // TTC 7199
	}
	the := Product{
		ID: "PDT-THE001", Name: "Thé vert bio 100 g",
		Description: "Thé vert sencha issu de l'agriculture biologique.",
		Category:    "alimentation", PriceHT: 450, TVABP: 550, // TTC 475
	}
	ecran := Product{
		ID: "PDT-ECRAN1", Name: "Écran 27 pouces QHD",
		Description: "Écran IPS 2560 × 1440, 165 Hz, pied réglable.",
		Category:    "informatique", PriceHT: 24999, TVABP: 2000, // TTC 29999
	}

	prix := func(centimes int64) *int64 { return &centimes }
	tests := []struct {
		name    string
		filtre  ProductFilter
		produit Product
		want    bool
	}{
		{"filtre vide : tout passe", ProductFilter{}, clavier, true},
		{"nom partiel", ProductFilter{Name: "clavier"}, clavier, true},
		{"nom sans majuscules", ProductFilter{Name: "CLAVIER"}, clavier, true},
		{"nom accentué sans majuscules", ProductFilter{Name: "écran"}, ecran, true},
		{"nom au milieu du texte", ProductFilter{Name: "vert"}, the, true},
		{"nom absent", ProductFilter{Name: "souris"}, clavier, false},
		{"description partielle", ProductFilter{Description: "biologique"}, the, true},
		{"description sans majuscules", ProductFilter{Description: "AZERTY"}, clavier, true},
		{"description absente", ProductFilter{Description: "biologique"}, clavier, false},
		{"catégorie exacte", ProductFilter{Category: "informatique"}, clavier, true},
		{"catégorie sans majuscules", ProductFilter{Category: "ALIMENTATION"}, the, true},
		{"catégorie partielle refusée", ProductFilter{Category: "inform"}, clavier, false},
		{"prix HT minimum inclus", ProductFilter{MinPriceHT: prix(5999)}, clavier, true},
		{"prix HT sous le minimum", ProductFilter{MinPriceHT: prix(6000)}, clavier, false},
		{"prix HT maximum inclus", ProductFilter{MaxPriceHT: prix(5999)}, clavier, true},
		{"prix HT au-dessus du maximum", ProductFilter{MaxPriceHT: prix(5998)}, clavier, false},
		{"fourchette HT", ProductFilter{MinPriceHT: prix(400), MaxPriceHT: prix(1000)}, the, true},
		{"fourchette HT : hors borne haute", ProductFilter{MinPriceHT: prix(400), MaxPriceHT: prix(1000)}, clavier, false},
		{"prix TTC minimum inclus", ProductFilter{MinPriceTTC: prix(475)}, the, true},
		{"prix TTC maximum inclus", ProductFilter{MaxPriceTTC: prix(475)}, the, true},
		{"prix TTC au-dessus du maximum", ProductFilter{MaxPriceTTC: prix(474)}, the, false},
		{"prix TTC sous le minimum", ProductFilter{MinPriceTTC: prix(476)}, the, false},
		{"critères combinés : tous vérifiés", ProductFilter{Name: "écran", Category: "informatique", MaxPriceTTC: prix(30000)}, ecran, true},
		{"critères combinés : un seul faux suffit", ProductFilter{Name: "écran", Category: "informatique", MaxPriceTTC: prix(30000)}, clavier, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.filtre.Match(tt.produit); got != tt.want {
				t.Errorf("Match(%s) = %t ; attendu %t", tt.produit.ID, got, tt.want)
			}
		})
	}
}
