package model

import (
	"errors"
	"testing"
	"time"
)

// TestLuhnValid vérifie l'algorithme seul, sur des numéros de test connus.
func TestLuhnValid(t *testing.T) {
	tests := []struct {
		name     string
		number   string
		expected bool
	}{
		{"exemple classique", "79927398713", true},
		{"visa de test", "4242424242424242", true},
		{"mastercard de test", "5555555555554444", true},
		{"amex de test (15 chiffres)", "378282246310005", true},
		{"dernier chiffre faux", "4242424242424241", false},
		{"deux chiffres inversés", "4242424242424224", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LuhnValid(tt.number); got != tt.expected {
				t.Errorf("LuhnValid(%q) = %t ; attendu %t", tt.number, got, tt.expected)
			}
		})
	}
}

// TestCardValidate vérifie toute la carte, avec une date du jour fixée au
// 29 novembre 2026 pour que le test donne toujours le même résultat.
func TestCardValidate(t *testing.T) {
	now := time.Date(2026, time.November, 29, 12, 0, 0, 0, time.UTC)
	valid := Card{Number: "4242424242424242", Expiry: "12/27", CVC: "123"}

	tests := []struct {
		name     string
		card     Card
		expected error // nil = la carte doit être acceptée
	}{
		{"carte valide", valid, nil},
		{"espaces dans le numéro", Card{"4242 4242 4242 4242", "12/27", "123"}, nil},
		{"expire ce mois-ci", Card{valid.Number, "11/26", "123"}, nil},
		{"numéro faux (Luhn)", Card{"4242424242424241", "12/27", "123"}, ErrCardNumber},
		{"numéro trop court", Card{"79927398713", "12/27", "123"}, ErrCardNumber},
		{"lettres dans le numéro", Card{"4242abcd42424242", "12/27", "123"}, ErrCardNumber},
		{"numéro vide", Card{"", "12/27", "123"}, ErrCardNumber},
		{"expirée le mois dernier", Card{valid.Number, "10/26", "123"}, ErrCardExpired},
		{"expirée l'an dernier", Card{valid.Number, "12/25", "123"}, ErrCardExpired},
		{"mois 13", Card{valid.Number, "13/27", "123"}, ErrCardExpiry},
		{"mois 00", Card{valid.Number, "00/27", "123"}, ErrCardExpiry},
		{"mois sur un chiffre", Card{valid.Number, "1/27", "123"}, ErrCardExpiry},
		{"tiret au lieu du slash", Card{valid.Number, "12-27", "123"}, ErrCardExpiry},
		{"CVC à 2 chiffres", Card{valid.Number, "12/27", "12"}, ErrCardCVC},
		{"CVC à 4 chiffres", Card{valid.Number, "12/27", "1234"}, ErrCardCVC},
		{"CVC avec une lettre", Card{valid.Number, "12/27", "12a"}, ErrCardCVC},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.card.Validate(now)
			if !errors.Is(err, tt.expected) { // errors.Is(nil, nil) vaut true
				t.Errorf("Validate() = %v ; attendu %v", err, tt.expected)
			}
		})
	}
}

// TestCardLast4 vérifie qu'on ne garde que les 4 derniers chiffres.
func TestCardLast4(t *testing.T) {
	tests := []struct {
		name     string
		number   string
		expected string
	}{
		{"numéro collé", "4242424242421234", "1234"},
		{"numéro avec espaces", "4242 4242 4242 9876", "9876"},
		{"numéro trop court", "12", "12"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Card{Number: tt.number}).Last4(); got != tt.expected {
				t.Errorf("Last4() = %q ; attendu %q", got, tt.expected)
			}
		})
	}
}
