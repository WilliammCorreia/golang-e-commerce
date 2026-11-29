// Command seed remplit la base de développement avec des données de
// démonstration (voir store.Seed).
package main

import (
	"errors"
	"log"
	"os"

	"e-commerce/internal/store"
)

func main() {
	// Même variable et même valeur par défaut que cmd/server.
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "ecommerce.db"
	}

	st, err := store.Open(path)
	if err != nil {
		log.Fatalf("ouverture de la base %s : %v", path, err)
	}
	defer st.Close()

	err = st.Seed()
	switch {
	case errors.Is(err, store.ErrAlreadySeeded):
		log.Printf("rien à faire : %v (supprime %s pour repartir de zéro)", err, path)
	case err != nil:
		log.Fatalf("seed : %v", err)
	default:
		log.Printf("données de démonstration insérées dans %s", path)
	}
}
