package model

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ConfirmRequest struct {
	Email       string `json:"email"`
	ConfirmCode string `json:"confirm_code"`
}
