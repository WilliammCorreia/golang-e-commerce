package model

// AuthRequest est le corps envoyé pour l'inscription et la connexion.
type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ConfirmRequest est le corps envoyé pour confirmer un compte avec son code.
type ConfirmRequest struct {
	Email       string `json:"email"`
	ConfirmCode string `json:"confirm_code"`
}

// CreateUserRequest est le corps envoyé par l'admin pour créer un compte.
type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	IsAdmin  bool   `json:"is_admin"`
}

// UpdateUserRequest est le corps envoyé par l'admin pour modifier un compte.
// Les pointeurs distinguent un champ absent (nil, non modifié) d'un champ envoyé à "" ou à false.
type UpdateUserRequest struct {
	Email   *string `json:"email,omitempty"`
	IsAdmin *bool   `json:"is_admin,omitempty"`
}

// ForgotPasswordRequest est le corps envoyé pour recevoir un code de réinitialisation.
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

// ResetPasswordRequest est le corps envoyé pour choisir un nouveau mot de passe
// avec le code reçu par mail.
type ResetPasswordRequest struct {
	Email     string `json:"email"`
	ResetCode string `json:"reset_code"`
	Password  string `json:"password"`
}
