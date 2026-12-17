package store

import (
	"slices"
	"testing"

	"e-commerce/internal/model"
)

// references extrait les références des produits, pour comparer facilement.
func references(produits []model.Product) []string {
	refs := make([]string, 0, len(produits))
	for _, p := range produits {
		refs = append(refs, p.ID)
	}
	return refs
}

// TestSearchProducts vérifie les cinq critères de recherche sur le catalogue
// du seed : nom, description, catégorie, fourchette de prix HT et de prix TTC.
func TestSearchProducts(t *testing.T) {
	s := newSeededStore(t)
	prix := func(centimes int64) *int64 { return &centimes }

	tests := []struct {
		name   string
		filtre model.ProductFilter
		want   []string
	}{
		{"filtre vide : tout le catalogue actif", model.ProductFilter{},
			[]string{"PDT-CAHIER", "PDT-CASQUE", "PDT-CLAVIE", "PDT-SOURIS", "PDT-THE001", "PDT-ECRAN1"}},
		{"nom partiel", model.ProductFilter{Name: "clavier"},
			[]string{"PDT-CLAVIE"}},
		{"nom sans majuscules", model.ProductFilter{Name: "CLAVIER"},
			[]string{"PDT-CLAVIE"}},
		{"nom accentué sans majuscules", model.ProductFilter{Name: "ÉCRAN"},
			[]string{"PDT-ECRAN1"}},
		{"description partielle", model.ProductFilter{Description: "réglable"},
			[]string{"PDT-ECRAN1"}},
		{"description sans majuscules", model.ProductFilter{Description: "BIOLOGIQUE"},
			[]string{"PDT-THE001"}},
		{"catégorie exacte", model.ProductFilter{Category: "alimentation"},
			[]string{"PDT-THE001"}},
		{"catégorie sans majuscules", model.ProductFilter{Category: "INFORMATIQUE"},
			[]string{"PDT-CLAVIE", "PDT-SOURIS", "PDT-ECRAN1"}},
		{"fourchette de prix HT", model.ProductFilter{MinPriceHT: prix(400), MaxPriceHT: prix(1000)},
			[]string{"PDT-THE001"}},
		{"prix HT maximum seul", model.ProductFilter{MaxPriceHT: prix(500)},
			[]string{"PDT-CAHIER", "PDT-THE001"}},
		{"fourchette de prix TTC", model.ProductFilter{MinPriceTTC: prix(5000), MaxPriceTTC: prix(10000)},
			[]string{"PDT-CASQUE", "PDT-CLAVIE"}},
		{"critères combinés", model.ProductFilter{Name: "c", Category: "informatique"},
			[]string{"PDT-CLAVIE", "PDT-ECRAN1"}},
		{"aucun résultat", model.ProductFilter{Name: "xyz"},
			[]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.SearchProducts(tt.filtre)
			if err != nil {
				t.Fatalf("SearchProducts() : %v", err)
			}
			if got == nil {
				t.Fatal("SearchProducts() = nil ; attendu une slice vide et pas nil")
			}
			if refs := references(got); !slices.Equal(refs, tt.want) {
				t.Errorf("SearchProducts() = %v ; attendu %v", refs, tt.want)
			}
		})
	}
}

// TestSearchProductsExclutDesindexe : un produit désindexé par l'admin sort du
// catalogue, donc de la recherche, même s'il correspond aux critères.
func TestSearchProductsExclutDesindexe(t *testing.T) {
	s := newSeededStore(t)

	archived, err := s.DeleteProduct("PDT-CLAVIE") // dans une commande : désindexé
	if err != nil || !archived {
		t.Fatalf("DeleteProduct() = (%t, %v) ; attendu (true, nil)", archived, err)
	}

	got, err := s.SearchProducts(model.ProductFilter{Name: "clavier"})
	if err != nil {
		t.Fatalf("SearchProducts() : %v", err)
	}
	if len(got) != 0 {
		t.Errorf("SearchProducts(clavier) = %v ; attendu aucun résultat", references(got))
	}

	tout, err := s.SearchProducts(model.ProductFilter{})
	if err != nil {
		t.Fatalf("SearchProducts() : %v", err)
	}
	if len(tout) != 5 || slices.Contains(references(tout), "PDT-CLAVIE") {
		t.Errorf("catalogue = %v ; attendu 5 produits sans PDT-CLAVIE", references(tout))
	}
}

// TestSearchProductsCatalogueVide : sans produit, la recherche renvoie une
// slice vide et pas nil (pour avoir [] en JSON).
func TestSearchProductsCatalogueVide(t *testing.T) {
	s := newProductStore(t) // base neuve, aucun produit

	got, err := s.SearchProducts(model.ProductFilter{})
	if err != nil {
		t.Fatalf("SearchProducts() : %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("SearchProducts() = %v ; attendu une slice vide", got)
	}
}
