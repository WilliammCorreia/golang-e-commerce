package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"e-commerce/internal/mailer"
	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// newProductRouter ouvre une base temporaire et renvoie le routeur, le store
// et un jeton de session administrateur prêt à l'emploi.
func newProductRouter(t *testing.T) (http.Handler, *store.Store, string) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open() : %v", err)
	}
	t.Cleanup(func() { st.Close() })

	admin, err := st.CreateUserByAdmin("admin@example.com", "hash-de-test", true)
	if err != nil {
		t.Fatalf("CreateUserByAdmin() : %v", err)
	}
	const token = "jeton-admin-de-test"
	if err := st.CreateSession(admin.ID, token); err != nil {
		t.Fatalf("CreateSession() : %v", err)
	}
	return NewRouter(st, mailer.LogMailer{}), st, token
}

// serveAs exécute une requête avec le jeton donné (vide : pas d'en-tête
// Authorization) et renvoie l'enregistreur de la réponse.
func serveAs(t *testing.T, h http.Handler, token, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// insertProduct ajoute un produit directement dans la base de test.
func insertProduct(t *testing.T, st *store.Store, reference, name string, active bool) model.Product {
	t.Helper()
	p := model.Product{
		ID:          reference,
		Name:        name,
		Description: "Description de test.",
		Category:    "informatique",
		PriceHT:     5999,
		TVABP:       2000,
		Active:      active,
	}
	if err := st.CreateProduct(p); err != nil {
		t.Fatalf("CreateProduct() : %v", err)
	}
	return p
}

// decodeData lit la partie data d'une réponse de l'API dans dest.
func decodeData(t *testing.T, rec *httptest.ResponseRecorder, dest any) {
	t.Helper()
	body := struct {
		Data json.RawMessage `json:"data"`
	}{}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("décodage de la réponse : %v", err)
	}
	if err := json.Unmarshal(body.Data, dest); err != nil {
		t.Fatalf("décodage des données : %v", err)
	}
}

func decodeProduct(t *testing.T, rec *httptest.ResponseRecorder) model.Product {
	t.Helper()
	var p model.Product
	decodeData(t, rec, &p)
	return p
}

func decodeProducts(t *testing.T, rec *httptest.ResponseRecorder) []model.Product {
	t.Helper()
	var products []model.Product
	decodeData(t, rec, &products)
	return products
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("décodage de l'erreur : %v", err)
	}
	return body.Error
}

func TestAdminListProducts(t *testing.T) {
	h, st, token := newProductRouter(t)
	insertProduct(t, st, "PDT-TEST01", "Alpha", true)
	insertProduct(t, st, "PDT-TEST02", "Bravo", true)
	insertProduct(t, st, "PDT-TEST03", "Charlie", false)

	rec := serveAs(t, h, token, http.MethodGet, "/admin/products", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	got := decodeProducts(t, rec)
	if len(got) != 3 {
		t.Fatalf("nombre de produits = %d ; attendu 3", len(got))
	}
	if got[2].ID != "PDT-TEST03" || got[2].Active {
		t.Errorf("dernier produit = %+v ; attendu PDT-TEST03 désindexé", got[2])
	}
}

func TestAdminShowProduct(t *testing.T) {
	tests := []struct {
		name   string
		active bool
	}{
		{"produit actif", true},
		{"produit désindexé", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, st, token := newProductRouter(t)
			want := insertProduct(t, st, "PDT-TEST01", "Clavier", tt.active)

			rec := serveAs(t, h, token, http.MethodGet, "/admin/products/PDT-TEST01", "")
			if rec.Code != http.StatusOK {
				t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
			}
			if got := decodeProduct(t, rec); got != want {
				t.Errorf("produit = %+v ; attendu %+v", got, want)
			}
		})
	}
}

func TestAdminShowProductNotFound(t *testing.T) {
	h, _, token := newProductRouter(t)
	rec := serveAs(t, h, token, http.MethodGet, "/admin/products/PDT-ABSENT", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d ; attendu %d", rec.Code, http.StatusNotFound)
	}
	if msg := decodeError(t, rec); msg == "" {
		t.Error("message d'erreur vide")
	}
}

func TestAdminCreateProduct(t *testing.T) {
	h, st, token := newProductRouter(t)
	// ni tva_bp ni active : les valeurs par défaut doivent s'appliquer.
	body := `{"name":"  Clavier mécanique ","description":"Un clavier.","category":"informatique","price_ht":5999}`

	rec := serveAs(t, h, token, http.MethodPost, "/admin/products", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	got := decodeProduct(t, rec)
	if !strings.HasPrefix(got.ID, "PDT-") || len(got.ID) != len("PDT-")+6 {
		t.Errorf("référence = %q ; attendu PDT-XXXXXX", got.ID)
	}
	if got.Name != "Clavier mécanique" || got.Category != "informatique" {
		t.Errorf("produit = %+v", got)
	}
	if got.PriceHT != 5999 || got.TVABP != 2000 || !got.Active {
		t.Errorf("produit = %+v ; attendu prix 5999, TVA 2000, actif", got)
	}
	stored, err := st.GetProduct(got.ID)
	if err != nil {
		t.Fatalf("GetProduct() : %v", err)
	}
	if stored != got {
		t.Errorf("produit stocké = %+v ; attendu %+v", stored, got)
	}
}

func TestAdminCreateProductInactive(t *testing.T) {
	h, st, token := newProductRouter(t)
	body := `{"name":"Brouillon","category":"test","price_ht":100,"tva_bp":550,"active":false}`

	rec := serveAs(t, h, token, http.MethodPost, "/admin/products", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	got := decodeProduct(t, rec)
	if got.Active || got.TVABP != 550 {
		t.Errorf("produit = %+v ; attendu inactif et TVA 550", got)
	}
	stored, err := st.GetProduct(got.ID)
	if err != nil || stored.Active {
		t.Errorf("GetProduct() = %+v, %v ; attendu un produit inactif", stored, err)
	}
}

func TestAdminCreateProductInvalid(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"nom vide", `{"name":" ","category":"test","price_ht":100}`},
		{"catégorie vide", `{"name":"Clavier","category":"","price_ht":100}`},
		{"prix négatif", `{"name":"Clavier","category":"test","price_ht":-1}`},
		{"TVA trop élevée", `{"name":"Clavier","category":"test","price_ht":100,"tva_bp":20000}`},
		{"TVA négative", `{"name":"Clavier","category":"test","price_ht":100,"tva_bp":-1}`},
		{"pas du JSON", `{`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _, token := newProductRouter(t)
			rec := serveAs(t, h, token, http.MethodPost, "/admin/products", tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
			if msg := decodeError(t, rec); msg == "" {
				t.Error("message d'erreur vide")
			}
		})
	}
}

func TestAdminUpdateProduct(t *testing.T) {
	h, st, token := newProductRouter(t)
	before := insertProduct(t, st, "PDT-TEST01", "Clavier", true)

	// active est absent : le produit doit rester actif.
	body := `{"name":"Clavier modifié","description":"Nouvelle description.","category":"audio","price_ht":1234,"tva_bp":550}`
	rec := serveAs(t, h, token, http.MethodPut, "/admin/products/PDT-TEST01", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	want := model.Product{
		ID:          before.ID,
		Name:        "Clavier modifié",
		Description: "Nouvelle description.",
		Category:    "audio",
		PriceHT:     1234,
		TVABP:       550,
		Active:      true,
	}
	if got := decodeProduct(t, rec); got != want {
		t.Errorf("produit = %+v ; attendu %+v", got, want)
	}
	stored, err := st.GetProduct(before.ID)
	if err != nil {
		t.Fatalf("GetProduct() : %v", err)
	}
	if stored != want {
		t.Errorf("produit stocké = %+v ; attendu %+v", stored, want)
	}

	// active envoyé à false : le produit est désindexé.
	body = `{"name":"Clavier modifié","category":"audio","price_ht":1234,"tva_bp":550,"active":false}`
	rec = serveAs(t, h, token, http.MethodPut, "/admin/products/PDT-TEST01", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := decodeProduct(t, rec); got.Active {
		t.Errorf("produit = %+v ; attendu désindexé", got)
	}
}

func TestAdminUpdateProductNotFound(t *testing.T) {
	h, _, token := newProductRouter(t)
	body := `{"name":"Clavier","category":"audio","price_ht":1234}`
	rec := serveAs(t, h, token, http.MethodPut, "/admin/products/PDT-ABSENT", body)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}

func TestAdminUpdateProductInvalid(t *testing.T) {
	h, st, token := newProductRouter(t)
	insertProduct(t, st, "PDT-TEST01", "Clavier", true)

	body := `{"name":"Clavier","category":"audio","price_ht":1234,"tva_bp":20000}`
	rec := serveAs(t, h, token, http.MethodPut, "/admin/products/PDT-TEST01", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestAdminDeleteProduct(t *testing.T) {
	h, st, token := newProductRouter(t)
	p := insertProduct(t, st, "PDT-TEST01", "Clavier", true)

	rec := serveAs(t, h, token, http.MethodDelete, "/admin/products/PDT-TEST01", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d ; attendu %d (%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	var result struct {
		Archived bool `json:"archived"`
	}
	decodeData(t, rec, &result)
	if result.Archived {
		t.Error("archived = true ; attendu false, le produit n'est référencé nulle part")
	}
	if _, err := st.GetProduct(p.ID); err == nil {
		t.Error("le produit existe encore après la suppression")
	}

	rec = serveAs(t, h, token, http.MethodDelete, "/admin/products/PDT-TEST01", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("second DELETE code = %d ; attendu %d", rec.Code, http.StatusNotFound)
	}
}

func TestAdminProductsExtendAdmin(t *testing.T) {
	h, st, adminToken := newProductRouter(t)
	insertProduct(t, st, "PDT-TEST01", "Clavier", true)

	client, err := st.CreateUserByAdmin("client@example.com", "hash-de-test", false)
	if err != nil {
		t.Fatalf("CreateUserByAdmin() : %v", err)
	}
	const clientToken = "jeton-client-de-test"
	if err := st.CreateSession(client.ID, clientToken); err != nil {
		t.Fatalf("CreateSession() : %v", err)
	}

	requests := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/admin/products", ""},
		{http.MethodGet, "/admin/products/PDT-TEST01", ""},
		{http.MethodPost, "/admin/products", `{"name":"X","category":"y","price_ht":1}`},
		{http.MethodPut, "/admin/products/PDT-TEST01", `{"name":"X","category":"y","price_ht":1}`},
		{http.MethodDelete, "/admin/products/PDT-TEST01", ""},
	}

	for _, rq := range requests {
		t.Run(rq.method+" "+rq.path, func(t *testing.T) {
			if rec := serveAs(t, h, "", rq.method, rq.path, rq.body); rec.Code != http.StatusUnauthorized {
				t.Errorf("sans jeton : code = %d ; attendu %d", rec.Code, http.StatusUnauthorized)
			}
			if rec := serveAs(t, h, clientToken, rq.method, rq.path, rq.body); rec.Code != http.StatusForbidden {
				t.Errorf("jeton client : code = %d ; attendu %d", rec.Code, http.StatusForbidden)
			}
		})
	}

	// L'admin, lui, passe.
	if rec := serveAs(t, h, adminToken, http.MethodGet, "/admin/products", ""); rec.Code != http.StatusOK {
		t.Errorf("jeton admin : code = %d ; attendu %d", rec.Code, http.StatusOK)
	}
}
