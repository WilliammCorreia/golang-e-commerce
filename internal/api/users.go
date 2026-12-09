package api

import (
	"log"
	"net/http"
	"errors"
	"strconv"
	"encoding/json"

	"e-commerce/internal/model"
	"e-commerce/internal/store"
	"e-commerce/internal/password"
)

type createUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

// Les pointeurs distinguent un champ absent (nil) d'un champ envoyé à "" ou à false.
type modifyUserRequest struct {
	Email   *string `json:"email"`
	IsAdmin *bool   `json:"is_admin"`
}

// pathID lit le {id} de l'URL. ok vaut false si ce n'est pas un nombre.
func pathID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil
}

func (a *API) handleListUsers(w http.ResponseWriter, r *http.Request) {
	var u []model.User
	u, err := a.store.ListUsers()
	if err != nil {
		log.Printf("listUsers : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "liste des utilisateurs",
		"data":    u,
	}
	writeJSON(w, http.StatusOK, body)
}

func (a *API) handleShowUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "identifiant incorrect")
		return
	}

	u, err := a.store.UserById(id)
	if errors.Is(err, store.ErrUserNotFound) {
		writeError(w, http.StatusBadRequest, "utilisateur introuvable")
		return
	}
	if err != nil {
		log.Printf("ShowUser : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "utilisateur demandé",
		"data":    u,
	}
	writeJSON(w, http.StatusOK, body)
}

func (a *API) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "identifiant invalide")
		return
	}

	if id == currentUser(r).ID {
		writeError(w, http.StatusConflict, "un administrateur ne peut pas supprimer son propre compte")
		return
	}

	err := a.store.DeleteUser(id)
	if errors.Is(err, store.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "utilisateur introuvable")
		return
	}
	if err != nil {
		log.Printf("deleteUser : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleConfirmUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "identifiant invalide")
		return
	}

	err := a.store.ConfirmUserByID(id)
	if errors.Is(err, store.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "utilisateur introuvable")
		return
	}
	if err != nil {
		log.Printf("confirmUser : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "compte confirmé",
		"data":    map[string]int64{"id": id},
	}
	writeJSON(w, http.StatusOK, body)
}

func (a *API) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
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

	hash, err := password.Hash(req.Password)
	if err != nil {
		log.Printf("createUser : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	user, err := a.store.CreateUserByAdmin(email, hash, req.IsAdmin)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "email déjà utilisé")
		return
	}
	if err != nil {
		log.Printf("createUser : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return	
	}

	body := map[string]any{
		"message": "compte créé",
		"data":    user,
	}
	writeJSON(w, http.StatusCreated, body)
}

func (a *API) handleModifyUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "identifiant invalide")
		return
	}

	var req modifyUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "corps de requête invalide")
		return
	}

	// un admin ne se retire pas son rôle
	if id == currentUser(r).ID && req.IsAdmin != nil && !*req.IsAdmin {
		writeError(w, http.StatusConflict, "un administrateur ne peut pas retirer son propre rôle")
		return
	}

	user, err := a.store.UserById(id)
	if errors.Is(err, store.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "utilisateur introuvable")
		return
	}
	if err != nil {
		log.Printf("modifyUser : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	if req.Email != nil {
		email, ok := normalizeEmail(*req.Email)
		if !ok {
			writeError(w, http.StatusBadRequest, "format de l'email invalide")
			return
		}
		user.Email = email
	}
	if req.IsAdmin != nil {
		user.IsAdmin = *req.IsAdmin
	}

	err = a.store.UpdateUser(user)
	if errors.Is(err, store.ErrEmailTaken) {
		writeError(w, http.StatusConflict, "email déjà utilisé")
		return
	}
	if errors.Is(err, store.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, "utilisateur introuvable")
		return
	}
	if err != nil {
		log.Printf("modifyUser : %v", err)
		writeError(w, http.StatusInternalServerError, "une erreur est survenue")
		return
	}

	body := map[string]any{
		"message": "compte modifié",
		"data":    user,
	}
	writeJSON(w, http.StatusOK, body)
}