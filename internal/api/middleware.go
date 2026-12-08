package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"e-commerce/internal/model"
	"e-commerce/internal/store"
)

// la documentation de Go demande de ne pas utiliser une simple string comme clé
type userKey struct{}

func bearerToken(r *http.Request) (string, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token, ok && token != ""
}

func (a *API) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "connexion requise")
			return
		}

		user, err := a.store.UserBySession(token)
		if errors.Is(err, store.ErrSessionNotFound) {
			writeError(w, http.StatusUnauthorized, "session invalide")
			return
		}

		if err != nil {
			log.Printf("auth: %v", err)
			writeError(w, http.StatusInternalServerError, "une erreur est survenue")
			return
		}

		ctx := context.WithValue(r.Context(), userKey{}, user)
		next(w, r.WithContext(ctx))
	}
}

func (a *API) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		user := currentUser(r)
		if !user.IsAdmin {
			writeError(w, http.StatusForbidden, "réservé aux administrateurs")
			return
		}

		next(w, r)
	})
}

func currentUser(r *http.Request) model.User {
	return r.Context().Value(userKey{}).(model.User)
}
