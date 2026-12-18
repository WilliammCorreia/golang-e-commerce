package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestDateFr(t *testing.T) {
	date := time.Date(2026, time.December, 18, 9, 5, 0, 0, time.Local)
	if got := dateFr(date); got != "18/12/2026 à 09:05" {
		t.Errorf("dateFr() = %q ; attendu %q", got, "18/12/2026 à 09:05")
	}
}

func TestParseProduits(t *testing.T) {
	tests := []struct {
		name   string
		saisie string
		refs   string // références et quantités attendues, ex. "PDT-CLAVIE:2 PDT-SOURIS:1"
		erreur bool
	}{
		{"un produit sans quantité", "PDT-CLAVIE", "PDT-CLAVIE:1", false},
		{"deux produits", "PDT-CLAVIE x2, PDT-SOURIS", "PDT-CLAVIE:2 PDT-SOURIS:1", false},
		{"minuscules et espaces", "  pdt-the001   X3 ,", "PDT-THE001:3", false},
		{"vide", " , ", "", true},
		{"quantité nulle", "PDT-CLAVIE x0", "", true},
		{"quantité illisible", "PDT-CLAVIE xdeux", "", true},
		{"trop de mots", "PDT-CLAVIE x2 merci", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items, err := parseProduits(tt.saisie)
			if (err != nil) != tt.erreur {
				t.Fatalf("erreur = %v ; erreur attendue : %t", err, tt.erreur)
			}
			var got []string
			for _, it := range items {
				got = append(got, fmt.Sprintf("%s:%d", it.ProductID, it.Quantity))
			}
			if strings.Join(got, " ") != tt.refs {
				t.Errorf("parseProduits(%q) = %q ; attendu %q", tt.saisie, strings.Join(got, " "), tt.refs)
			}
		})
	}
}
