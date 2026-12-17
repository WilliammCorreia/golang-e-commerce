package store

import (
	"errors"
	"path/filepath"
	"testing"

	"e-commerce/internal/model"
)

func TestDeleteUser(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
		{"compte existant", 2, nil},
		{"compte inexistant", 67, ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)
			err := s.DeleteUser(tt.id)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("DeleteUser(%d) : %v, attendu : %v", tt.id, err, tt.wantErr)
			}
		})
	}
}

func TestCreateUserByAdmin(t *testing.T) {
	tests := []struct {
		name         string
		email        string
		passwordHash string
		isAdmin      bool
		wantUser     model.User
		wantErr      error
	}{
		{
			name:         "nouveau compte",
			email:        "test@test.com",
			passwordHash: "TESTtest00!!",
			isAdmin:      false,
			wantUser:     model.User{ID: 5, Email: "test@test.com", IsAdmin: false, Confirmed: true},
			wantErr:      nil,
		},
		{
			name:         "email déjà utilisé",
			email:        "alice@example.com",
			passwordHash: "AliceBoutique2026!",
			isAdmin:      false,
			wantUser:     model.User{ID: 0, Email: "", IsAdmin: false, Confirmed: false},
			wantErr:      ErrEmailTaken,
		},
		{
			name:         "nouvel admin",
			email:        "admin2@example.com",
			passwordHash: "Admin2Boutique2026!",
			isAdmin:      true,
			wantUser:     model.User{ID: 5, Email: "admin2@example.com", IsAdmin: true, Confirmed: true},
			wantErr:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)
			user, err := s.CreateUserByAdmin(tt.email, tt.passwordHash, tt.isAdmin)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Erreur : %v, attendu : %v", err, tt.wantErr)
			}
			if user.ID != tt.wantUser.ID {
				t.Errorf("ID = %d, attendu : %d", user.ID, tt.wantUser.ID)
			}
			if user.Confirmed != tt.wantUser.Confirmed {
				t.Errorf("Confirmed = %t, attendu : %t", user.Confirmed, tt.wantUser.Confirmed)
			}
			if user.Email != tt.wantUser.Email {
				t.Errorf("Email : %q, attendu : %q", user.Email, tt.wantUser.Email)
			}
			if user.IsAdmin != tt.wantUser.IsAdmin {
				t.Errorf("Email : %t, attendu : %t", user.IsAdmin, tt.wantUser.IsAdmin)
			}
		})
	}
}

func TestListUsers(t *testing.T) {
	s := newSeededStore(t)

	users, err := s.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers : %v", err)
	}

	want := []string{"admin@boutique.fr", "alice@example.com", "bruno@example.com", "charlie@example.com"}
	if len(users) != len(want) {
		t.Fatalf("%d comptes, attendu %d", len(users), len(want))
	}
	for i, u := range users {
		if u.Email != want[i] {
			t.Errorf("users[%d].Email = %q, attendu %q", i, u.Email, want[i])
		}
		if u.PasswordHash != "" {
			t.Errorf("users[%d] contient un hash : la liste ne doit pas le lire", i)
		}
	}
}

func TestListUsersBaseVide(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "vide.db")) // base neuve sans seed
	if err != nil {
		t.Fatalf("Open : %v", err)
	}
	t.Cleanup(func() { s.Close() })

	users, err := s.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers : %v", err)
	}
	// Une slice nil deviendrait null en JSON : on veut une slice vide, donc [].
	if users == nil || len(users) != 0 {
		t.Errorf("ListUsers() = %#v, attendu une slice vide non nil", users)
	}
}

func TestUserById(t *testing.T) {
	tests := []struct {
		name      string
		id        int64
		wantEmail string
		wantErr   error
	}{
		{"compte existant", 2, "alice@example.com", nil},
		{"compte inexistant", 999, "", ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)

			user, err := s.UserById(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UserById(%d) : erreur %v, attendu %v", tt.id, err, tt.wantErr)
			}
			if user.Email != tt.wantEmail {
				t.Errorf("Email = %q, attendu %q", user.Email, tt.wantEmail)
			}
		})
	}
}

func TestUpdateUser(t *testing.T) {
	tests := []struct {
		name    string
		user    model.User // ce qu'on enregistre
		wantErr error
	}{
		{"changer l'email", model.User{ID: 3, Email: "bruno.martin@example.com"}, nil},
		{"passer admin", model.User{ID: 3, Email: "bruno@example.com", IsAdmin: true}, nil},
		{"email déjà pris", model.User{ID: 3, Email: "alice@example.com"}, ErrEmailTaken},
		{"compte inexistant", model.User{ID: 999, Email: "x@example.com"}, ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)

			err := s.UpdateUser(tt.user)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("UpdateUser : erreur %v, attendu %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}

			// On relit la base : c'est elle qui compte, pas ce qu'on a envoyé.
			got, err := s.UserById(tt.user.ID)
			if err != nil {
				t.Fatalf("relecture : %v", err)
			}
			if got.Email != tt.user.Email || got.IsAdmin != tt.user.IsAdmin {
				t.Errorf("en base : (%q, admin=%t), attendu (%q, admin=%t)",
					got.Email, got.IsAdmin, tt.user.Email, tt.user.IsAdmin)
			}
		})
	}
}

func TestConfirmUserByID(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		wantErr error
	}{
		{"compte non confirmé (charlie)", 4, nil},
		{"compte déjà confirmé (alice)", 2, nil},
		{"compte inexistant", 999, ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)

			err := s.ConfirmUserByID(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ConfirmUserByID(%d) : erreur %v, attendu %v", tt.id, err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}

			got, err := s.UserById(tt.id)
			if err != nil {
				t.Fatalf("relecture : %v", err)
			}
			if !got.Confirmed {
				t.Errorf("Confirmed = false après confirmation")
			}
		})
	}
}

func TestSessions(t *testing.T) {
	s := newSeededStore(t)
	aliceID := userID(t, s, "alice@example.com")

	// 1. Une session créée retrouve son utilisateur.
	if err := s.CreateSession(aliceID, "JETON-TEST"); err != nil {
		t.Fatalf("CreateSession : %v", err)
	}
	user, err := s.UserBySession("JETON-TEST")
	if err != nil {
		t.Fatalf("UserBySession : %v", err)
	}
	if user.Email != "alice@example.com" {
		t.Errorf("UserBySession : %q, attendu alice@example.com", user.Email)
	}

	// 2. Une fois supprimée, la session n'existe plus.
	if err := s.DeleteSession("JETON-TEST"); err != nil {
		t.Fatalf("DeleteSession : %v", err)
	}
	if _, err := s.UserBySession("JETON-TEST"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("après DeleteSession : erreur %v, attendu %v", err, ErrSessionNotFound)
	}
}

func TestDeleteUserSupprimeSesSessions(t *testing.T) {
	s := newSeededStore(t)
	aliceID := userID(t, s, "alice@example.com")

	if err := s.CreateSession(aliceID, "JETON-ALICE"); err != nil {
		t.Fatalf("CreateSession : %v", err)
	}
	if err := s.DeleteUser(aliceID); err != nil {
		t.Fatalf("DeleteUser : %v", err)
	}

	// ON DELETE CASCADE : le jeton d'alice ne doit plus ouvrir de session.
	if _, err := s.UserBySession("JETON-ALICE"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("session d'un compte supprimé : erreur %v, attendu %v", err, ErrSessionNotFound)
	}
}

func TestCreateUser(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr error
	}{
		{"nouvel email", "diane@example.com", nil},
		{"email déjà pris", "alice@example.com", ErrEmailTaken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)

			err := s.CreateUser(tt.email, "hash-factice", "CODE42")
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CreateUser(%q) : erreur %v, attendu %v", tt.email, err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}

			// Inscription classique : le compte existe mais n'est pas confirmé.
			u, err := s.UserByEmail(tt.email)
			if err != nil {
				t.Fatalf("UserByEmail : %v", err)
			}
			if u.Confirmed || u.IsAdmin {
				t.Errorf("nouveau compte : confirmed=%t admin=%t, attendu false/false", u.Confirmed, u.IsAdmin)
			}
		})
	}
}

func TestConfirmUser(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		code    string
		wantErr error
	}{
		{"bon code", "charlie@example.com", "ABC123", nil},
		{"mauvais code", "charlie@example.com", "ZZZ999", ErrInvalidConfirmCode},
		{"email inconnu", "personne@example.com", "ABC123", ErrInvalidConfirmCode},
		{"compte déjà confirmé", "alice@example.com", "ABC123", ErrInvalidConfirmCode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)

			err := s.ConfirmUser(tt.email, tt.code)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ConfirmUser(%q, %q) : erreur %v, attendu %v", tt.email, tt.code, err, tt.wantErr)
			}
		})
	}
}

func TestUserByEmail(t *testing.T) {
	s := newSeededStore(t)

	u, err := s.UserByEmail("alice@example.com")
	if err != nil {
		t.Fatalf("compte existant : %v", err)
	}
	// La connexion compare le mot de passe à ce hash : il doit être lu.
	if u.PasswordHash == "" {
		t.Errorf("PasswordHash vide : la connexion ne pourrait pas vérifier le mot de passe")
	}

	if _, err := s.UserByEmail("personne@example.com"); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("compte inexistant : erreur %v, attendu %v", err, ErrUserNotFound)
	}
}

func TestSetResetCode(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr error
	}{
		{"compte existant", "alice@example.com", nil},
		{"compte inexistant", "personne@example.com", ErrUserNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)
			err := s.SetResetCode(tt.email, "RESET1")

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("SetResetCode(%q) : %v, attendu : %v", tt.email, err, tt.wantErr)
			}
		})
	}
}

func TestResetPassword(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		code    string
		wantErr error
	}{
		{"bon code", "alice@example.com", "RESET1", nil},
		{"mauvais code", "alice@example.com", "FAUX00", ErrInvalidResetCode},
		{"code vide", "alice@example.com", "", ErrInvalidResetCode},
		{"code d'un autre compte", "bruno@example.com", "RESET1", ErrInvalidResetCode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSeededStore(t)
			if err := s.SetResetCode("alice@example.com", "RESET1"); err != nil {
				t.Fatalf("SetResetCode : %v", err)
			}

			err := s.ResetPassword(tt.email, tt.code, "nouveau-hash")
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ResetPassword(%q, %q) : %v, attendu : %v", tt.email, tt.code, err, tt.wantErr)
			}
		})
	}
}

func TestResetPasswordEffets(t *testing.T) {
	s := newSeededStore(t)
	aliceID := userID(t, s, "alice@example.com")
	if err := s.CreateSession(aliceID, "JETON-ALICE"); err != nil {
		t.Fatalf("CreateSession : %v", err)
	}
	if err := s.SetResetCode("alice@example.com", "RESET1"); err != nil {
		t.Fatalf("SetResetCode : %v", err)
	}
	if err := s.ResetPassword("alice@example.com", "RESET1", "nouveau-hash"); err != nil {
		t.Fatalf("ResetPassword : %v", err)
	}

	// 1. Le mot de passe a changé.
	user, err := s.UserByEmail("alice@example.com")
	if err != nil {
		t.Fatalf("UserByEmail : %v", err)
	}
	if user.PasswordHash != "nouveau-hash" {
		t.Errorf("hash : %q, attendu nouveau-hash", user.PasswordHash)
	}

	// 2. Les anciennes sessions sont fermées.
	if _, err := s.UserBySession("JETON-ALICE"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("session après réinitialisation : %v, attendu %v", err, ErrSessionNotFound)
	}

	// 3. Le code ne sert qu'une fois.
	if err := s.ResetPassword("alice@example.com", "RESET1", "autre-hash"); !errors.Is(err, ErrInvalidResetCode) {
		t.Errorf("code réutilisé : %v, attendu %v", err, ErrInvalidResetCode)
	}
}
