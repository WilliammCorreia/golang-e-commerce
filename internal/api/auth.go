package api

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"e-commerce/internal/ids"
	"e-commerce/internal/password"
	"e-commerce/internal/store"
)

type authRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type confirmRequest struct {
	Email       string `json:"email"`
	ConfirmCode string `json:"confirm_code"`
}

// normalizeEmail met l'email en minuscules, sans espaces autour, et vérifie qu'il contient un @ 
func normalizeEmail(raw string) (string, bool) {
	email := strings.ToLower(strings.TrimSpace(raw))
	return email, strings.Contains(email, "@")
}

func (a *API) handleRegister(w http.ResponseWriter, r *http.Request) {
	req := authRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "erreur lors de la récupération de l'email et du password")
		return
	}

	email, ok := normalizeEmail(req.Email)
	if !ok {
		writeError(w, http.StatusBadRequest, "format de l'email invalide")
		return
	}

	if len(req.Password) < 12 {
		writeError(w, http.StatusBadRequest, "le mot de passe doit contenir au moins 12 caractères")
		return
	}

	passwordHashed, err := password.Hash(req.Password)
	if err != nil {
		log.Printf("register : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	confirmCode := ids.Code()

	if err := a.store.CreateUser(email, passwordHashed, confirmCode); err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			writeError(w, http.StatusConflict, "email déjà utilisé")
			return
		}
		log.Printf("register : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	if err := a.mailer.Send(email, "Confirmez votre inscription", "Ton code : "+confirmCode); err != nil {
		log.Printf("register : %v", err)
	}

	body := map[string]any{
		"message": "compte créé avec succès",
		"data":    map[string]string{"email": email},
	}
	writeJSON(w, http.StatusCreated, body)
}

func (a *API) handleConfirm(w http.ResponseWriter, r *http.Request) {
	req := confirmRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "erreur lors de la récupération de l'email et du code de confirmation")
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !strings.Contains(email, "@") {
		writeError(w, http.StatusBadRequest, "format de l'email invalide")
		return
	}

	confirmCode := strings.ToUpper(strings.TrimSpace(req.ConfirmCode))
	if len(confirmCode) == 0 {
		writeError(w, http.StatusBadRequest, "le code de confirmation est requis")
		return
	}

	if err := a.store.ConfirmUser(email, confirmCode); err != nil {
		if errors.Is(err, store.ErrInvalidConfirmCode) {
			writeError(w, http.StatusBadRequest, "code de confirmation invalide")
			return
		}
		log.Printf("confirm : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "compte confirmé avec succès",
		"data":    map[string]string{"email": email},
	}
	writeJSON(w, http.StatusOK, body)
}

func (a *API) handleLogin(w http.ResponseWriter, r *http.Request) {
	req := authRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "erreur lors de la récupération de l'email et du password")
		return
	}

	email, ok := normalizeEmail(req.Email)
	if !ok {
		writeError(w, http.StatusBadRequest, "format de l'email invalide")
		return
	}

	user, err := a.store.UserByEmail(email)
	if errors.Is(err, store.ErrUserNotFound) {
		writeError(w, http.StatusUnauthorized, "email ou mot de passe invalide")
		return
	}
	if err != nil {
		log.Printf("login : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	isPwdCorrect := password.Check(req.Password, user.PasswordHash)
	if !isPwdCorrect {
		writeError(w, http.StatusUnauthorized, "email ou mot de passe invalide")
		return
	}

	if !user.Confirmed {
		writeError(w, http.StatusForbidden, "compte non confirmé")
		return
	}

	token := rand.Text()
	if err := a.store.CreateSession(user.ID, token); err != nil {
		log.Printf("login : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "connexion réussie",
		"data":    map[string]any{"token": token},
	}
	writeJSON(w, http.StatusOK, body)
}

func (a *API) handleMe(w http.ResponseWriter, r *http.Request) {
	body := map[string]any{
		"message": "utilisateur courant",
		"data":    currentUser(r),
	}
	writeJSON(w, http.StatusOK, body)
}

func (a *API) handleLogout(w http.ResponseWriter, r *http.Request) {
	token, ok := bearerToken(r)
	if !ok {
		log.Print("logout : erreur")
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	err := a.store.DeleteSession(token)
	if err != nil {
		log.Printf("logout: %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "session supprimée",
	}
	writeJSON(w, http.StatusNoContent, body)
}
