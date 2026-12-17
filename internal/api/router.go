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

	mux.HandleFunc("GET /admin/users", a.requireAdmin(a.handleListUsers))
	mux.HandleFunc("GET /admin/users/{id}", a.requireAdmin(a.handleShowUser))
	mux.HandleFunc("POST /admin/users", a.requireAdmin(a.handleCreateUser))
	mux.HandleFunc("PATCH /admin/users/{id}", a.requireAdmin(a.handleModifyUser))
	mux.HandleFunc("DELETE /admin/users/{id}", a.requireAdmin(a.handleDeleteUser))
	mux.HandleFunc("POST /admin/users/{id}/confirm", a.requireAdmin(a.handleConfirmUser))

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
