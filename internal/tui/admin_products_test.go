package tui

import (
	"testing"

	"e-commerce/internal/model"
)

// TestParseEuros vérifie la conversion des euros saisis en centimes, sans
// passer par float64.
func TestParseEuros(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{"virgule", "59,99", 5999, false},
		{"point", "59.99", 5999, false},
		{"un chiffre après la virgule", "1.2", 120, false},
		{"euros seuls", "59", 5900, false},
		{"zéro", "0", 0, false},
		{"zéro centime", "0,05", 5, false},
		{"espaces autour", " 12,50 ", 1250, false},
		{"vide", "", 0, true},
		{"lettres", "abc", 0, true},
		{"négatif", "-1", 0, true},
		{"trois décimales", "1.234", 0, true},
		{"point sans centimes", "1.", 0, true},
		{"deux points", "1.2.3", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseEuros(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseEuros(%q) erreur = %v ; attendu erreur = %t", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseEuros(%q) = %d ; attendu %d", tt.input, got, tt.want)
			}
		})
	}
}

// TestFormatEuros vérifie l'affichage des prix en centimes.
func TestFormatEuros(t *testing.T) {
	tests := []struct {
		name  string
		cents int64
		want  string
	}{
		{"zéro", 0, "0,00 €"},
		{"centimes", 5, "0,05 €"},
		{"prix du seed", 5999, "59,99 €"},
		{"plus de mille", 100000, "1000,00 €"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatEuros(tt.cents); got != tt.want {
				t.Errorf("formatEuros(%d) = %q ; attendu %q", tt.cents, got, tt.want)
			}
		})
	}
}

// TestFormatTVA vérifie l'affichage des taux en points de base.
func TestFormatTVA(t *testing.T) {
	tests := []struct {
		name string
		bp   int64
		want string
	}{
		{"20 %", 2000, "20,00 %"},
		{"10 %", 1000, "10,00 %"},
		{"5,5 %", 550, "5,50 %"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatTVA(tt.bp); got != tt.want {
				t.Errorf("formatTVA(%d) = %q ; attendu %q", tt.bp, got, tt.want)
			}
		})
	}
}

// TestLignesProduits vérifie les colonnes du tableau de l'admin : référence,
// nom, catégorie, état, prix HT, TVA et prix TTC.
func TestLignesProduits(t *testing.T) {
	rows := lignesProduits([]model.Product{
		{ID: "PDT-TEST01", Name: "Clavier", Category: "informatique", PriceHT: 5999, TVABP: 2000, Active: true},
		{ID: "PDT-TEST02", Name: "Thé", Category: "alimentation", PriceHT: 450, TVABP: 550, Active: false},
	})

	if len(rows) != 2 {
		t.Fatalf("nombre de lignes = %d ; attendu 2", len(rows))
	}
	want := []string{"PDT-TEST01", "Clavier", "informatique", "actif", "59,99 €", "20,00 %", "71,99 €"}
	for i, colonne := range want {
		if rows[0][i] != colonne {
			t.Errorf("première ligne, colonne %d = %q ; attendu %q", i, rows[0][i], colonne)
		}
	}
	if rows[1][3] != "désindexé" || rows[1][5] != "5,50 %" || rows[1][6] != "4,75 €" {
		t.Errorf("deuxième ligne = %v", rows[1])
	}
}
