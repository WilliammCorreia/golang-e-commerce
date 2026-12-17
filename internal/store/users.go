package store

import (
	"database/sql"
	"errors"
	"fmt"

	"e-commerce/internal/model"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Pour savoir si l'email est déjà pris
func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}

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

	if isUniqueViolation(err) {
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

// UserById renvoie le compte qui a cet ID
func (s *Store) UserById(id int64) (model.User, error) {
	var u model.User
	err := s.db.QueryRow(
		`SELECT id, email, password_hash, is_admin, confirmed FROM users WHERE id = ?`, id,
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

// ListUsers récupère tous les utilisateurs
func (s *Store) ListUsers() ([]model.User, error) {
	users := []model.User{}

	rows, err := s.db.Query(`SELECT id, email, is_admin, confirmed FROM users ORDER BY email`)
	if err != nil {
		return nil, fmt.Errorf("lecture des utilisateurs : %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var u model.User
		err := rows.Scan(&u.ID, &u.Email, &u.IsAdmin, &u.Confirmed)
		if err != nil {
			return nil, fmt.Errorf("lecture d'un utilisateur : %w", err)
		}

		users = append(users, u)
	}

	// Next ne dit pas pourquoi il s'est arrêté : rows.Err le dit
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("liste des utilisateurs : %w", err)
	}

	return users, nil
}

// DeleteUser supprime le compte id. Ses sessions disparaissent avec lui
func (s *Store) DeleteUser(id int64) error {
	res, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("suppression de l'utilisateur : %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("suppression de l'utilisateur : %w", err)
	}
	if n == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ConfirmUserByID confirme le compte id sans demander de code : réservé à l'admin.
func (s *Store) ConfirmUserByID(id int64) error {
	res, err := s.db.Exec(`UPDATE users SET confirmed = 1, confirm_code = NULL WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("confirmation de l'utilisateur : %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("confirmation de l'utilisateur : %w", err)
	}
	if n == 0 {
		return ErrUserNotFound
	}
	return nil
}

// CreateUserByAdmin crée un compte déjà confirmé : l'admin n'a pas besoin de code
func (s *Store) CreateUserByAdmin(email, passwordHash string, isAdmin bool) (model.User, error) {
	res, err := s.db.Exec(
		`INSERT INTO users (email, password_hash, is_admin, confirmed) VALUES (?, ?, ?, 1)`,
		email, passwordHash, isAdmin,
	)
	if isUniqueViolation(err) {
		return model.User{}, ErrEmailTaken
	}
	if err != nil {
		return model.User{}, fmt.Errorf("création de l'utilisateur : %w", err)
	}

	id, err := res.LastInsertId() // l'id que SQLite vient d'attribuer
	if err != nil {
		return model.User{}, fmt.Errorf("création de l'utilisateur : %w", err)
	}
	return model.User{ID: id, Email: email, IsAdmin: isAdmin, Confirmed: true}, nil
}

// UpdateUser enregistre l'email et le rôle de u
func (s *Store) UpdateUser(u model.User) error {
	res, err := s.db.Exec(
		`UPDATE users SET email = ?, is_admin = ? WHERE id = ?`,
		u.Email, u.IsAdmin, u.ID,
	)
	if isUniqueViolation(err) {
		return ErrEmailTaken
	}
	if err != nil {
		return fmt.Errorf("modification de l'utilisateur : %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("modification de l'utilisateur : %w", err)
	}
	if n == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ErrInvalidResetCode signale un code de réinitialisation faux ou déjà utilisé.
var ErrInvalidResetCode = errors.New("code de réinitialisation invalide")

// SetResetCode enregistre le code de réinitialisation du compte email.
// Un nouveau code remplace l'ancien.
func (s *Store) SetResetCode(email, code string) error {
	res, err := s.db.Exec(`UPDATE users SET reset_code = ? WHERE email = ?`, code, email)
	if err != nil {
		return fmt.Errorf("enregistrement du code de réinitialisation : %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("enregistrement du code de réinitialisation : %w", err)
	}
	if n == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ResetPassword remplace le mot de passe du compte email si code est le bon.
// Le code ne sert qu'une fois, et toutes les sessions du compte sont fermées.
// Ces deux écritures sont liées : elles sont faites dans une transaction.
func (s *Store) ResetPassword(email, code, passwordHash string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("réinitialisation du mot de passe : %w", err)
	}
	defer tx.Rollback() // annule tout si on sort avant Commit ; sans effet après

	res, err := tx.Exec(
		`UPDATE users SET password_hash = ?, reset_code = NULL WHERE email = ? AND reset_code = ?`,
		passwordHash, email, code,
	)
	if err != nil {
		return fmt.Errorf("réinitialisation du mot de passe : %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("réinitialisation du mot de passe : %w", err)
	}
	if n == 0 {
		return ErrInvalidResetCode // mauvais email, mauvais code ou code déjà utilisé
	}

	// Celui qui avait volé une session est déconnecté.
	_, err = tx.Exec(`DELETE FROM sessions WHERE user_id = (SELECT id FROM users WHERE email = ?)`, email)
	if err != nil {
		return fmt.Errorf("fermeture des sessions : %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("réinitialisation du mot de passe : %w", err)
	}
	return nil
}
