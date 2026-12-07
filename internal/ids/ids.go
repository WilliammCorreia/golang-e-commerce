package ids

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
)

// Préfixes des identifiants métier.
const (
	Product = "PDT"
	Basket  = "BSK"
	Order   = "CMD"
)

const (
	// alphabet contient les caractères autorisés dans un identifiant.
	alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// randomLength est le nombre de caractères tirés au hasard.
	randomLength = 6
)

// ErrInvalidPrefix indique que le préfixe n'est pas l'une des constantes
// Product, Basket ou Order. Il se teste avec errors.Is.
var ErrInvalidPrefix = errors.New("préfixe invalide")

func randomString(n int) string {
	out := make([]byte, 0, n)
	buf := make([]byte, 1)

	for len(out) < n {
		rand.Read(buf)

		// 252 = 7 × 36. On jette 252 à 255 : sinon, 0, 1, 2 et 3 sortiraient
		// un peu plus souvent que les autres caractères.
		if buf[0] >= 252 {
			continue
		}
		out = append(out, alphabet[buf[0]%36])
	}

	return string(out)
}

// New renvoie un identifiant de la forme « PRÉ-XXXXXX » : l'un des préfixes
// Product, Basket ou Order, un tiret, puis 6 caractères tirés au hasard parmi
// 0-9A-Z. Le préfixe est insensible à la casse et les espaces autour sont
// ignorés.
// Tout autre préfixe renvoie une erreur qui satisfait
// errors.Is(err, ErrInvalidPrefix).
func New(prefix string) (string, error) {
	prefix = strings.ToUpper(strings.TrimSpace(prefix))

	switch prefix {
	case Product, Basket, Order:
		return prefix + "-" + randomString(randomLength), nil
	}

	return "", fmt.Errorf("%w : %q, attendu %s, %s ou %s", ErrInvalidPrefix, prefix, Product, Basket, Order)
}

// Code renvoie un code aléatoire de 6 caractères parmi 0-9A-Z, sans préfixe.
// Il sert aux codes de confirmation et de réinitialisation du mot de passe.
func Code() string {
	return randomString(randomLength)
}
