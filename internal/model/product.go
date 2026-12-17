package model

// Product est un article du catalogue. Les prix sont exprimés en centimes
// (int64), jamais en float64, pour éviter les erreurs d'arrondi.
type Product struct {
	ID          string `json:"id"`          // référence métier, ex. PDT-7D2K8N
	Name        string `json:"name"`        // nom affiché
	Description string `json:"description"` // description libre
	Category    string `json:"category"`    // catégorie de recherche
	PriceHT     int64  `json:"price_ht"`    // prix HT en centimes
	TVABP       int64  `json:"tva_bp"`      // taux de TVA en points de base : 2000 = 20 %
	Active      bool   `json:"active"`      // false = désindexé, absent du catalogue
}

// PriceTTC renvoie le prix TTC du produit en centimes. Le calcul reste à un
// seul endroit : la fonction PriceTTC de ce package.
func (p Product) PriceTTC() int64 {
	return PriceTTC(p.PriceHT, p.TVABP)
}

// ProductRequest est le corps envoyé par l'admin pour créer ou modifier un
// produit. TVABP et Active sont des pointeurs pour distinguer un champ absent
// (nil : taux par défaut à la création, valeur actuelle conservée en
// modification) d'un champ envoyé à 0 ou à false.
type ProductRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
	PriceHT     int64  `json:"price_ht"`
	TVABP       *int64 `json:"tva_bp,omitempty"`
	Active      *bool  `json:"active,omitempty"`
}
