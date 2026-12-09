package store

import (
	"database/sql"
	"errors"
	"fmt"

	"e-commerce/internal/model"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrEmailTaken est une erreur qui indique que l'email fourni est déjà utilisé par un autre utilisateur.
var ErrEmailTaken = errors.New("email déjà utilisé")

// ErrInvalidConfirmCode est une erreur qui indique que le code de confirmation fourni est invalide.
var ErrInvalidConfirmCode = errors.New("code de confirmation invalide")

// CreateUser crée un nouvel utilisateur dans la base de données avec l'email, le mot de passe hashé et le code de confirmation fournis.
func (s *Store) CreateUser(email, passwordHash, confirmCode string) error {
	_, err := s.db.Exec(
		`INSERT INTO users (email, password_hash, confirm_code) VALUES (?, ?, ?)`,
		email, passwordHash, confirmCode,
	)

	var sqliteErr *sqlite.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
		return ErrEmailTaken
	}
	if err != nil {
		return fmt.Errorf("création de l'utilisateur : %w", err)
	}
	return nil
}

// ConfirmUser confirme un utilisateur en vérifiant l'email et le code de confirmation fournis. Si la confirmation est réussie, l'utilisateur est marqué comme confirmé dans la base de données.
func (s *Store) ConfirmUser(email, confirmCode string) error {
	res, err := s.db.Exec(
		`UPDATE users SET confirmed = 1, confirm_code = NULL WHERE email = ? AND confirm_code = ?`,
		email, confirmCode,
	)
	if err != nil {
		return fmt.Errorf("confirmation de l'utilisateur : %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("récupération du nombre de lignes affectées : %w", err)
	}
	if rowsAffected == 0 {
		return ErrInvalidConfirmCode
	}

	return nil
}

// ErrUserNotFound signale qu'aucun compte n'a cet email
var ErrUserNotFound = errors.New("utilisateur introuvable")

// UserByEmail renvoie le compte qui a cet email
func (s *Store) UserByEmail(email string) (model.User, error) {
	var u model.User
	err := s.db.QueryRow(
		`SELECT id, email, password_hash, is_admin, confirmed FROM users WHERE email = ?`, email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.IsAdmin, &u.Confirmed)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrUserNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("lecture de l'utilisateur : %w", err)
	}

	return u, nil
}

// ErrSessionNotFound signale qu'aucune session n'a ce token
var ErrSessionNotFound = errors.New("session introuvable")

// UserBySession renvoie le compte qui a cette session
func (s *Store) UserBySession(token string) (model.User, error) {
	var u model.User
	err := s.db.QueryRow(
		`SELECT u.id, u.email, u.password_hash, u.is_admin, u.confirmed
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ?`, token,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.IsAdmin, &u.Confirmed)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrSessionNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("lecture de la session : %w", err)
	}

	return u, nil
}

// CreateSession créée une session pour ce user
func (s *Store) CreateSession(userID int64, token string) error {
	_, err := s.db.Exec(`INSERT INTO sessions (token, user_id) VALUES (?, ?)`, token, userID)
	if err != nil {
		return fmt.Errorf("création de la session : %w", err)
	}

	return nil
}

// DeleteSession supprime la session
func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	if err != nil {
		return fmt.Errorf("suppression de la session : %w", err)
	}

	return nil
}
