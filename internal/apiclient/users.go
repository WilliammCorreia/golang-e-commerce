package apiclient

import (
	"fmt"

	"e-commerce/internal/model"
)

// userPath renvoie le chemin d'un compte, par exemple /admin/users/42.
func userPath(id int64) string {
	return fmt.Sprintf("/admin/users/%d", id)
}

// ListUsers renvoie tous les comptes, triés par email (GET /admin/users).
func (c *Client) ListUsers() ([]model.User, error) {
	var out struct {
		Data []model.User `json:"data"`
	}

	if err := c.call("GET", "/admin/users", nil, &out); err != nil {
		return nil, fmt.Errorf("liste des utilisateurs : %w", err)
	}
	return out.Data, nil
}

// User renvoie le compte id (GET /admin/users/{id}).
func (c *Client) User(id int64) (model.User, error) {
	var out struct {
		Data model.User `json:"data"`
	}

	if err := c.call("GET", userPath(id), nil, &out); err != nil {
		return model.User{}, fmt.Errorf("lecture de l'utilisateur %d : %w", id, err)
	}
	return out.Data, nil
}

// CreateUser crée un compte déjà confirmé (POST /admin/users).
func (c *Client) CreateUser(email, password string, isAdmin bool) (model.User, error) {
	req := model.CreateUserRequest{Email: email, Password: password, IsAdmin: isAdmin}
	var out struct {
		Data model.User `json:"data"`
	}

	if err := c.call("POST", "/admin/users", req, &out); err != nil {
		return model.User{}, fmt.Errorf("création de l'utilisateur : %w", err)
	}
	return out.Data, nil
}

// UpdateUser modifie le compte id (PATCH /admin/users/{id}).
// Seuls les champs non nil de req sont modifiés.
func (c *Client) UpdateUser(id int64, req model.UpdateUserRequest) (model.User, error) {
	var out struct {
		Data model.User `json:"data"`
	}

	if err := c.call("PATCH", userPath(id), req, &out); err != nil {
		return model.User{}, fmt.Errorf("modification de l'utilisateur %d : %w", id, err)
	}
	return out.Data, nil
}

// DeleteUser supprime le compte id (DELETE /admin/users/{id}). L'API répond 204, sans corps.
func (c *Client) DeleteUser(id int64) error {
	if err := c.call("DELETE", userPath(id), nil, nil); err != nil {
		return fmt.Errorf("suppression de l'utilisateur %d : %w", id, err)
	}
	return nil
}

// ConfirmUser confirme le compte id sans code (POST /admin/users/{id}/confirm).
func (c *Client) ConfirmUser(id int64) error {
	if err := c.call("POST", userPath(id)+"/confirm", nil, nil); err != nil {
		return fmt.Errorf("confirmation de l'utilisateur %d : %w", id, err)
	}
	return nil
}
