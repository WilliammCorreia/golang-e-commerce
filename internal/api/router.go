package api

import (
	"net/http"

	"e-commerce/internal/store"
)

type API struct {
	store  *store.Store
	mailer Mailer
}

type Mailer interface {
	Send(to, subject, body string) error
}

func NewRouter(s *store.Store, m Mailer) http.Handler {
	a := &API{store: s, mailer: m}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.handleHealth)

	mux.HandleFunc("POST /auth/register", a.handleRegister)
	mux.HandleFunc("POST /auth/confirm", a.handleConfirm)
	mux.HandleFunc("POST /auth/login", a.handleLogin)
	mux.HandleFunc("POST /auth/forgot", a.handleForgotPassword)
	mux.HandleFunc("POST /auth/reset", a.handleResetPassword)
	mux.HandleFunc("GET /auth/me", a.requireAuth(a.handleMe))
	mux.HandleFunc("POST /auth/logout", a.requireAuth(a.handleLogout))

	mux.HandleFunc("GET /cart", a.requireAuth(a.handleShowCart))
	mux.HandleFunc("POST /cart/items", a.requireAuth(a.handleAddCartItem))
	mux.HandleFunc("PUT /cart/items/{id}", a.requireAuth(a.handleUpdateCartItem))
	mux.HandleFunc("DELETE /cart/items/{id}", a.requireAuth(a.handleRemoveCartItem))

	mux.HandleFunc("GET /products", a.requireAuth(a.handleSearchProducts))

	mux.HandleFunc("GET /orders", a.requireAuth(a.handleListOrders))
	mux.HandleFunc("GET /orders/{id}", a.requireAuth(a.handleShowOrder))
	mux.HandleFunc("POST /orders", a.requireAuth(a.handlePayCart))

	mux.HandleFunc("GET /admin/users", a.requireAdmin(a.handleListUsers))
	mux.HandleFunc("GET /admin/users/{id}", a.requireAdmin(a.handleShowUser))
	mux.HandleFunc("POST /admin/users", a.requireAdmin(a.handleCreateUser))
	mux.HandleFunc("PATCH /admin/users/{id}", a.requireAdmin(a.handleModifyUser))
	mux.HandleFunc("DELETE /admin/users/{id}", a.requireAdmin(a.handleDeleteUser))
	mux.HandleFunc("POST /admin/users/{id}/confirm", a.requireAdmin(a.handleConfirmUser))

	mux.HandleFunc("GET /admin/products", a.requireAdmin(a.handleAdminListProducts))
	mux.HandleFunc("GET /admin/products/{id}", a.requireAdmin(a.handleAdminShowProduct))
	mux.HandleFunc("POST /admin/products", a.requireAdmin(a.handleAdminCreateProduct))
	mux.HandleFunc("PUT /admin/products/{id}", a.requireAdmin(a.handleAdminUpdateProduct))
	mux.HandleFunc("DELETE /admin/products/{id}", a.requireAdmin(a.handleAdminDeleteProduct))

	mux.HandleFunc("GET /admin/orders", a.requireAdmin(a.handleAdminListOrders))
	mux.HandleFunc("GET /admin/orders/{id}", a.requireAdmin(a.handleAdminShowOrder))
	mux.HandleFunc("POST /admin/orders", a.requireAdmin(a.handleAdminCreateOrder))
	mux.HandleFunc("PATCH /admin/orders/{id}/status", a.requireAdmin(a.handleAdminUpdateOrderStatus))

	return mux
}

func (a *API) handleHealth(w http.ResponseWriter, r *http.Request) {
	body := map[string]string{"status": "ok"}
	if err := a.store.Ping(); err != nil {
		writeError(w, http.StatusServiceUnavailable, "la connexion avec la base de données a échoué")
		return
	}
	writeJSON(w, http.StatusOK, body)
}
