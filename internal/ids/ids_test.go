package ids

import (
	"errors"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		want   string // préfixe normalisé, tiret compris
	}{
		{"produit", Product, "PDT-"},
		{"panier", Basket, "BSK-"},
		{"commande", Order, "CMD-"},
		{"minuscules", "bsk", "BSK-"},
		{"espaces autour", "  BSK  ", "BSK-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := New(tt.prefix)
			if err != nil {
				t.Fatalf("New(%q) = erreur %v; attendu nil", tt.prefix, err)
			}

			if len(id) != 10 {
				t.Errorf("New(%q) = %q; longueur %d, attendu 10", tt.prefix, id, len(id))
			}

			if !strings.HasPrefix(id, tt.want) {
				t.Errorf("New(%q) = %q; attendu le préfixe %q", tt.prefix, id, tt.want)
			}

			for _, c := range id[len(tt.want):] {
				if !strings.Contains(alphabet, string(c)) {
					t.Errorf("New(%q) = %q; caractère %c non valide", tt.prefix, id, c)
				}
			}
		})
	}
}

func TestNewInvalidPrefix(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
	}{
		{"vide", ""},
		{"trop court", "BS"},
		{"trop long", "BSKT"},
		{"préfixe inconnu", "XYZ"},
		{"préfixe proche", "PDX"},
		{"tiret", "BS-K"},
		{"espace à l'intérieur", "B S"},
		{"caractère interdit", "BS_"},
		{"accent", "BSÉ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := New(tt.prefix)
			if !errors.Is(err, ErrInvalidPrefix) {
				t.Errorf("New(%q) = erreur %v; attendu ErrInvalidPrefix", tt.prefix, err)
			}
			if id != "" {
				t.Errorf("New(%q) = %q; attendu une chaîne vide en cas d'erreur", tt.prefix, id)
			}
		})
	}
}

func TestNewUnique(t *testing.T) {
	const n = 1000
	seen := make(map[string]bool, n)

	for i := 0; i < n; i++ {
		id, err := New(Basket)
		if err != nil {
			t.Fatalf("New(%q) = erreur %v; attendu nil", Basket, err)
		}
		if seen[id] {
			t.Fatalf("New(%q) a renvoyé deux fois %q", Basket, id)
		}
		seen[id] = true
	}
}

func TestCode(t *testing.T) {
	result := Code()
	if len(result) != 6 {
		t.Errorf("Code() = %q; longueur %d, attendu 6", result, len(result))
	}

	for _, c := range result {
		if !strings.Contains(alphabet, string(c)) {
			t.Errorf("Code() = %q; caractère %c non valide", result, c)
		}
	}

	if result == Code() {
		t.Error("Code() a renvoyé deux fois le même code")
	}
}
