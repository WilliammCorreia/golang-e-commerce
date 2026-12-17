package tui

import (
	"testing"

	"e-commerce/internal/model"
)

// TestParsePrixOptionnel vérifie la conversion des bornes de prix : un champ
// vide ne filtre pas (nil), sinon c'est parseEuros qui s'applique.
func TestParsePrixOptionnel(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64 // ignoré si wantNil vaut true
		wantNil bool
		wantErr bool
	}{
		{"vide", "", 0, true, false},
		{"espaces", "   ", 0, true, false},
		{"virgule", "59,99", 5999, false, false},
		{"point", "59.99", 5999, false, false},
		{"euros seuls", "59", 5900, false, false},
		{"zéro", "0", 0, false, false},
		{"lettres", "abc", 0, false, true},
		{"négatif", "-1", 0, false, true},
		{"trois décimales", "1.234", 0, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePrixOptionnel(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parsePrixOptionnel(%q) erreur = %v ; attendu erreur = %t", tt.input, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if (got == nil) != tt.wantNil {
				t.Fatalf("parsePrixOptionnel(%q) = %v ; attendu nil = %t", tt.input, got, tt.wantNil)
			}
			if !tt.wantNil && *got != tt.want {
				t.Errorf("parsePrixOptionnel(%q) = %d ; attendu %d", tt.input, *got, tt.want)
			}
		})
	}
}

// TestLignesCatalogue vérifie les colonnes du tableau des résultats : référence,
// nom, catégorie, prix HT, TVA et prix TTC.
func TestLignesCatalogue(t *testing.T) {
	rows := lignesCatalogue([]model.Product{
		{ID: "PDT-THE001", Name: "Thé vert bio 100 g", Category: "alimentation", PriceHT: 450, TVABP: 550, Active: true},
		{ID: "PDT-CLAVIE", Name: "Clavier mécanique", Category: "informatique", PriceHT: 5999, TVABP: 2000, Active: true},
	})

	if len(rows) != 2 {
		t.Fatalf("nombre de lignes = %d ; attendu 2", len(rows))
	}
	want := []string{"PDT-THE001", "Thé vert bio 100 g", "alimentation", "4,50 €", "5,50 %", "4,75 €"}
	for i, colonne := range want {
		if rows[0][i] != colonne {
			t.Errorf("première ligne, colonne %d = %q ; attendu %q", i, rows[0][i], colonne)
		}
	}
	if rows[1][3] != "59,99 €" || rows[1][5] != "71,99 €" {
		t.Errorf("deuxième ligne = %v ; attendu 59,99 € HT et 71,99 € TTC", rows[1])
	}
}
