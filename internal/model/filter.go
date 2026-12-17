package model

import "strings"

// ProductFilter est la recherche du catalogue. Chaque critère est facultatif :
// la valeur zéro ("" ou nil) veut dire « ne filtre pas ». Les critères
// présents se combinent : un produit doit les vérifier tous.
type ProductFilter struct {
	Name        string // morceau du nom, sans tenir compte des majuscules
	Description string // morceau de la description, sans tenir compte des majuscules
	Category    string // catégorie exacte, sans tenir compte des majuscules
	MinPriceHT  *int64 // prix HT minimum en centimes, inclus (nil = pas de borne)
	MaxPriceHT  *int64 // prix HT maximum en centimes, inclus (nil = pas de borne)
	MinPriceTTC *int64 // prix TTC minimum en centimes, inclus (nil = pas de borne)
	MaxPriceTTC *int64 // prix TTC maximum en centimes, inclus (nil = pas de borne)
}

// Match indique si p répond à tous les critères du filtre.
func (f ProductFilter) Match(p Product) bool {
	if f.Name != "" && !contient(p.Name, f.Name) {
		return false
	}
	if f.Description != "" && !contient(p.Description, f.Description) {
		return false
	}
	if f.Category != "" && !strings.EqualFold(p.Category, f.Category) {
		return false
	}
	return dansFourchette(p.PriceHT, f.MinPriceHT, f.MaxPriceHT) &&
		dansFourchette(p.PriceTTC(), f.MinPriceTTC, f.MaxPriceTTC)
}

// contient fait une recherche partielle sans tenir compte des majuscules.
// strings.ToLower gère aussi les lettres accentuées (É → é), contrairement à
// LIKE dans SQLite.
func contient(texte, morceau string) bool {
	return strings.Contains(strings.ToLower(texte), strings.ToLower(morceau))
}

// dansFourchette vérifie que valeur est entre min et max, bornes incluses.
// Un pointeur nil veut dire « pas de borne » de ce côté.
func dansFourchette(valeur int64, min, max *int64) bool {
	if min != nil && valeur < *min {
		return false
	}
	if max != nil && valeur > *max {
		return false
	}
	return true
}
