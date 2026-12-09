package model

// User est l'utilisateur
type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	IsAdmin      bool   `json:"is_admin"`
	Confirmed    bool   `json:"confirmed"`
}
