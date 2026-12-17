package apiclient

import (
	"fmt"

	"e-commerce/internal/model"
)

// Register crée un compte (POST /auth/register). Le code de confirmation part par mail.
func (c *Client) Register(email, password string) error {
	req := model.AuthRequest{Email: email, Password: password}

	if err := c.call("POST", "/auth/register", req, nil); err != nil {
		return fmt.Errorf("inscription : %w", err)
	}
	return nil
}

// Confirm valide le compte avec le code reçu (POST /auth/confirm).
func (c *Client) Confirm(email, code string) error {
	req := model.ConfirmRequest{Email: email, ConfirmCode: code}

	if err := c.call("POST", "/auth/confirm", req, nil); err != nil {
		return fmt.Errorf("confirmation du compte : %w", err)
	}
	return nil
}

// Login connecte l'utilisateur (POST /auth/login). Sauvegarde le token côté client.
func (c *Client) Login(email, password string) error {
	req := model.AuthRequest{Email: email, Password: password}
	var out struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}

	if err := c.call("POST", "/auth/login", req, &out); err != nil {
		return fmt.Errorf("connexion : %w", err)
	}
	c.SetToken(out.Data.Token)
	return nil
}

// Me retourne les informations sur l'utilisateur connecté (GET /auth/me)
func (c *Client) Me() (model.User, error) {
	var out struct {
		Data model.User `json:"data"`
	}

	if err := c.call("GET", "/auth/me", nil, &out); err != nil {
		return model.User{}, fmt.Errorf("information sur l'utilisateur connecté : %w", err)
	}

	return out.Data, nil
}

// Logout déconnecte l'utilisateur (POST /auth/logout)
func (c *Client) Logout() error {
	if err := c.call("POST", "/auth/logout", nil, nil); err != nil {
		return fmt.Errorf("déconnexion : %w", err)
	}
	c.SetToken("")
	return nil
}

// ForgotPassword demande un code de réinitialisation par mail (POST /auth/forgot).
// L'API répond pareil, que le compte existe ou non.
func (c *Client) ForgotPassword(email string) error {
	req := model.ForgotPasswordRequest{Email: email}

	if err := c.call("POST", "/auth/forgot", req, nil); err != nil {
		return fmt.Errorf("mot de passe oublié : %w", err)
	}
	return nil
}

// ResetPassword choisit un nouveau mot de passe avec le code reçu (POST /auth/reset).
func (c *Client) ResetPassword(email, code, password string) error {
	req := model.ResetPasswordRequest{Email: email, ResetCode: code, Password: password}

	if err := c.call("POST", "/auth/reset", req, nil); err != nil {
		return fmt.Errorf("réinitialisation du mot de passe : %w", err)
	}
	return nil
}
