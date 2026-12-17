package store

import (
	"errors"
	"path/filepath"
	"testing"

	"e-commerce/internal/model"
)

// newProductStore ouvre une base SQLite vide dans un dossier temporaire.
func newProductStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open() : %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// testProduct construit un produit valide pour les tests.
func testProduct(reference string) model.Product {
	return model.Product{
		ID:          reference,
		Name:        "Clavier de test",
		Description: "Un clavier pour les tests.",
		Category:    "informatique",
		PriceHT:     5999,
		TVABP:       2000,
		Active:      true,
	}
}

func TestCreateAndGetProduct(t *testing.T) {
	st := newProductStore(t)
	want := testProduct("PDT-TEST01")

	if err := st.CreateProduct(want); err != nil {
		t.Fatalf("CreateProduct() : %v", err)
	}

	got, err := st.GetProduct(want.ID)
	if err != nil {
		t.Fatalf("GetProduct() : %v", err)
	}
	if got != want {
		t.Errorf("GetProduct() = %+v ; attendu %+v", got, want)
	}
}

func TestGetProductNotFound(t *testing.T) {
	st := newProductStore(t)
	if _, err := st.GetProduct("PDT-ABSENT"); !errors.Is(err, ErrProductNotFound) {
		t.Errorf("GetProduct() = %v ; attendu ErrProductNotFound", err)
	}
}

func TestCreateProductInactive(t *testing.T) {
	st := newProductStore(t)
	p := testProduct("PDT-TEST02")
	p.Active = false

	if err := st.CreateProduct(p); err != nil {
		t.Fatalf("CreateProduct() : %v", err)
	}

	got, err := st.GetProduct(p.ID)
	if err != nil {
		t.Fatalf("GetProduct() : %v", err)
	}
	if got.Active {
		t.Error("Active = true ; attendu false")
	}
}

func TestCreateProductDuplicateReference(t *testing.T) {
	st := newProductStore(t)
	p := testProduct("PDT-TEST01")

	if err := st.CreateProduct(p); err != nil {
		t.Fatalf("premier CreateProduct() : %v", err)
	}
	if err := st.CreateProduct(p); !errors.Is(err, ErrProductReferenceTaken) {
		t.Errorf("second CreateProduct() = %v ; attendu ErrProductReferenceTaken", err)
	}
}

func TestListProducts(t *testing.T) {
	st := newProductStore(t)
	alpha := testProduct("PDT-TEST01")
	alpha.Name = "Alpha"
	bravo := testProduct("PDT-TEST02")
	bravo.Name = "Bravo"
	charlie := testProduct("PDT-TEST03")
	charlie.Name = "Charlie"
	charlie.Active = false

	for _, p := range []model.Product{bravo, alpha, charlie} { // désordre exprès
		if err := st.CreateProduct(p); err != nil {
			t.Fatalf("CreateProduct(%s) : %v", p.ID, err)
		}
	}

	t.Run("catalogue sans les désindexés", func(t *testing.T) {
		got, err := st.ListProducts(false)
		if err != nil {
			t.Fatalf("ListProducts(false) : %v", err)
		}
		if len(got) != 2 {
			t.Fatalf("ListProducts(false) a renvoyé %d produits ; attendu 2", len(got))
		}
		if got[0].ID != alpha.ID || got[1].ID != bravo.ID {
			t.Errorf("ordre = %s, %s ; attendu %s, %s", got[0].ID, got[1].ID, alpha.ID, bravo.ID)
		}
	})

	t.Run("admin avec les désindexés", func(t *testing.T) {
		got, err := st.ListProducts(true)
		if err != nil {
			t.Fatalf("ListProducts(true) : %v", err)
		}
		if len(got) != 3 {
			t.Fatalf("ListProducts(true) a renvoyé %d produits ; attendu 3", len(got))
		}
		if got[2].ID != charlie.ID || got[2].Active {
			t.Errorf("dernier produit = %+v ; attendu %s désindexé", got[2], charlie.ID)
		}
	})
}

func TestListProductsEmpty(t *testing.T) {
	st := newProductStore(t)
	got, err := st.ListProducts(false)
	if err != nil {
		t.Fatalf("ListProducts(false) : %v", err)
	}
	if got == nil {
		t.Error("ListProducts(false) = nil ; attendu une slice vide")
	}
	if len(got) != 0 {
		t.Errorf("ListProducts(false) a renvoyé %d produits ; attendu 0", len(got))
	}
}

func TestUpdateProduct(t *testing.T) {
	st := newProductStore(t)
	p := testProduct("PDT-TEST01")
	if err := st.CreateProduct(p); err != nil {
		t.Fatalf("CreateProduct() : %v", err)
	}

	p.Name = "Clavier modifié"
	p.Description = "Description modifiée."
	p.Category = "audio"
	p.PriceHT = 1234
	p.TVABP = 550
	p.Active = false

	if err := st.UpdateProduct(p); err != nil {
		t.Fatalf("UpdateProduct() : %v", err)
	}
	got, err := st.GetProduct(p.ID)
	if err != nil {
		t.Fatalf("GetProduct() : %v", err)
	}
	if got != p {
		t.Errorf("GetProduct() = %+v ; attendu %+v", got, p)
	}

	// Même contenu : la mise à jour doit réussir, pas renvoyer « introuvable ».
	if err := st.UpdateProduct(p); err != nil {
		t.Errorf("UpdateProduct() sans changement : %v", err)
	}

	p.Active = true // réindexation
	if err := st.UpdateProduct(p); err != nil {
		t.Fatalf("UpdateProduct() de réindexation : %v", err)
	}
	got, err = st.GetProduct(p.ID)
	if err != nil {
		t.Fatalf("GetProduct() après réindexation : %v", err)
	}
	if !got.Active {
		t.Error("Active = false ; attendu true après réindexation")
	}
}

func TestUpdateProductNotFound(t *testing.T) {
	st := newProductStore(t)
	if err := st.UpdateProduct(testProduct("PDT-ABSENT")); !errors.Is(err, ErrProductNotFound) {
		t.Errorf("UpdateProduct() = %v ; attendu ErrProductNotFound", err)
	}
}

func TestDeleteProductHard(t *testing.T) {
	st := newProductStore(t)
	p := testProduct("PDT-TEST01")
	if err := st.CreateProduct(p); err != nil {
		t.Fatalf("CreateProduct() : %v", err)
	}

	archived, err := st.DeleteProduct(p.ID)
	if err != nil {
		t.Fatalf("DeleteProduct() : %v", err)
	}
	if archived {
		t.Error("archived = true ; attendu false")
	}
	if _, err := st.GetProduct(p.ID); !errors.Is(err, ErrProductNotFound) {
		t.Errorf("GetProduct() après suppression = %v ; attendu ErrProductNotFound", err)
	}
}

func TestDeleteProductNotFound(t *testing.T) {
	st := newProductStore(t)
	archived, err := st.DeleteProduct("PDT-ABSENT")
	if !errors.Is(err, ErrProductNotFound) {
		t.Errorf("DeleteProduct() = %v ; attendu ErrProductNotFound", err)
	}
	if archived {
		t.Error("archived = true ; attendu false")
	}
}

// Avec le seed : PDT-CLAVIE figure dans la commande CMD-ALICE1, PDT-ECRAN1
// dans le panier de bruno. Ces deux produits sont désindexés, pas supprimés.
func TestDeleteProductReferenced(t *testing.T) {
	tests := []struct {
		name      string
		reference string
	}{
		{"produit d'une commande", "PDT-CLAVIE"},
		{"produit d'un panier", "PDT-ECRAN1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := newSeededStore(t)

			archived, err := st.DeleteProduct(tt.reference)
			if err != nil {
				t.Fatalf("DeleteProduct() : %v", err)
			}
			if !archived {
				t.Error("archived = false ; attendu true")
			}

			got, err := st.GetProduct(tt.reference)
			if err != nil {
				t.Fatalf("GetProduct() : %v", err)
			}
			if got.Active {
				t.Error("Active = true ; attendu false après désindexation")
			}

			// Une seconde suppression ne change rien : le produit reste désindexé.
			if archived, err := st.DeleteProduct(tt.reference); err != nil || !archived {
				t.Errorf("second DeleteProduct() = (%t, %v) ; attendu (true, nil)", archived, err)
			}
		})
	}
}
