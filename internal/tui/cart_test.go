package tui

import (
	"testing"

	"e-commerce/internal/model"
)

// TestParseQuantite vérifie que la quantité saisie est un entier au moins égal
// à 1.
func TestParseQuantite(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{"un", "1", 1, false},
		{"douze", "12", 12, false},
		{"espaces autour", " 3 ", 3, false},
		{"zéro", "0", 0, true},
		{"négatif", "-2", 0, true},
		{"vide", "", 0, true},
		{"lettres", "deux", 0, true},
		{"à virgule", "1.5", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseQuantite(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseQuantite(%q) erreur = %v ; attendu erreur = %t", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseQuantite(%q) = %d ; attendu %d", tt.input, got, tt.want)
			}
		})
	}
}

// TestLignesPanier vérifie les colonnes du tableau du panier : référence, nom,
// prix unitaire TTC, quantité et total TTC de la ligne. Un produit désindexé
// par l'admin est signalé « (indisponible) » dans la colonne du nom.
func TestLignesPanier(t *testing.T) {
	rows := lignesPanier([]model.CartItem{
		{ProductID: "PDT-THE001", Name: "Thé vert bio 100 g", UnitPriceTTC: 475, Quantity: 3, Available: true},
		{ProductID: "PDT-CAHIER", Name: "Cahier A5 ligné", UnitPriceTTC: 368, Quantity: 1, Available: true},
		{ProductID: "PDT-ECRAN1", Name: "Écran 27 pouces QHD", UnitPriceTTC: 29999, Quantity: 1, Available: false},
	})

	if len(rows) != 3 {
		t.Fatalf("nombre de lignes = %d ; attendu 3", len(rows))
	}
	want := []string{"PDT-THE001", "Thé vert bio 100 g", "4,75 €", "3", "14,25 €"}
	for i, colonne := range want {
		if rows[0][i] != colonne {
			t.Errorf("première ligne, colonne %d = %q ; attendu %q", i, rows[0][i], colonne)
		}
	}
	if rows[1][4] != "3,68 €" {
		t.Errorf("total de la deuxième ligne = %q ; attendu %q", rows[1][4], "3,68 €")
	}
	if rows[2][1] != "Écran 27 pouces QHD (indisponible)" {
		t.Errorf("nom de la ligne désindexée = %q ; attendu le suffixe (indisponible)", rows[2][1])
	}
}
