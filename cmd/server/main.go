package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"e-commerce/internal/api"
	"e-commerce/internal/mailer"
	"e-commerce/internal/store"
)

func main() {
	st, err := store.Open(getenv("DB_PATH", "ecommerce.db"))
	if err != nil {
		log.Fatalf("ouverture de la connexion à la base de données : %v", err)
	}

	server := &http.Server{
		Addr:         getenv("LISTEN_ADDR", ":8080"),
		Handler:      api.NewRouter(st, choisirMailer()),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Printf("Serveur démarré sur %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

// choisirMailer renvoie ResendMailer si RESEND_API_KEY est définie (en prod), sinon LogMailer, qui écrit les emails dans les logs (en développement)
func choisirMailer() api.Mailer {
	key := os.Getenv("RESEND_API_KEY")
	if key == "" {
		log.Printf("emails : écrits dans les logs (RESEND_API_KEY absente)")
		return mailer.LogMailer{}
	}

	from := os.Getenv("MAIL_FROM")
	if from == "" {
		log.Fatal("MAIL_FROM est obligatoire avec RESEND_API_KEY, ex. « WYV Boutique <noreply@willix.fr> »")
	}
	log.Printf("emails : envoyés par Resend depuis %s", from)
	return mailer.NewResendMailer(key, from)
}