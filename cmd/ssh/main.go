package main

import (
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"

	"e-commerce/internal/apiclient"
	"e-commerce/internal/tui"
)

func main() {
	apiURL := getenv("API_URL", "http://localhost:8080")

	srv, err := wish.NewServer(
		wish.WithAddress(getenv("SSH_ADDR", ":2222")),
		wish.WithHostKeyPath("ssh_keys/id_ed25519"),
		wish.WithMiddleware(
			bubbletea.Middleware(handler(apiURL)),
			activeterm.Middleware(),
			logging.MiddlewareWithLogger(log.Default()),
		),
	)
	if err != nil {
		log.Fatalf("création du serveur SSH : %v", err)
	}

	log.Printf("Serveur SSH démarré sur %s (API : %s)", srv.Addr, apiURL)
	log.Fatal(srv.ListenAndServe())
}

// handler renvoie la fonction que wish appelle à chaque connexion SSH.
func handler(apiURL string) bubbletea.Handler {
	return func(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
		api := apiclient.New(apiURL)

		if sess.User() == "admin" {
			return tui.NewAdminModel(api), nil
		}
		return tui.NewClientModel(api), nil
	}
}

// getenv lit une variable d'environnement, ou renvoie fallback si elle est vide.
func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
