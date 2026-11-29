package model

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// Erreurs de validation d'une carte. Ce sont des erreurs « sentinelles »
// (module 7) : l'API les teste avec errors.Is pour choisir son message.
var (
	ErrCardNumber  = errors.New("numéro de carte invalide")
	ErrCardExpiry  = errors.New("date d'expiration invalide (format MM/AA)")
	ErrCardExpired = errors.New("carte expirée")
	ErrCardCVC     = errors.New("CVC invalide (3 chiffres)")
)

// Card est la carte saisie au paiement. Elle voyage seulement dans la requête
// envoyée à l'API : on ne la stocke jamais, on n'en garde que Last4.
type Card struct {
	Number string `json:"number"` // ex. "4242 4242 4242 4242" (espaces acceptés)
	Expiry string `json:"expiry"` // MM/AA, ex. "12/27"
	CVC    string `json:"cvc"`    // 3 chiffres
}

// Validate vérifie la carte et renvoie la première erreur trouvée, ou nil.
// now est passé en paramètre (et non lu avec time.Now) pour que les tests
// puissent choisir la date du jour.
func (c Card) Validate(now time.Time) error {
	number := normalizeNumber(c.Number)
	if len(number) < 13 || len(number) > 19 || !onlyDigits(number) || !LuhnValid(number) {
		return ErrCardNumber
	}
	if err := checkExpiry(c.Expiry, now); err != nil {
		return err
	}
	if len(c.CVC) != 3 || !onlyDigits(c.CVC) {
		return ErrCardCVC
	}
	return nil
}

// Last4 renvoie les 4 derniers chiffres du numéro : la seule partie de la
// carte qu'on a le droit d'enregistrer.
func (c Card) Last4() string {
	number := normalizeNumber(c.Number)
	if len(number) < 4 {
		return number
	}
	return number[len(number)-4:] // découpage d'une chaîne : de len-4 jusqu'à la fin
}

// LuhnValid applique l'algorithme de Luhn à un numéro composé uniquement de
// chiffres. En partant de la droite, on double un chiffre sur deux (en
// retirant 9 si le double dépasse 9), on additionne tout, et le total doit
// être un multiple de 10.
func LuhnValid(number string) bool {
	sum := 0
	double := false // le dernier chiffre (tout à droite) n'est pas doublé
	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0') // '7' - '0' = 7 : l'octet devient un nombre
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double // on alterne : doublé, pas doublé, doublé...
	}
	return sum%10 == 0
}

// checkExpiry vérifie le format MM/AA et que la carte n'est pas expirée. Une
// carte reste valable jusqu'à la fin de son mois d'expiration.
func checkExpiry(expiry string, now time.Time) error {
	mm, aa, ok := strings.Cut(expiry, "/") // "12/27" → "12", "27", true
	if !ok || len(mm) != 2 || len(aa) != 2 || !onlyDigits(mm) || !onlyDigits(aa) {
		return ErrCardExpiry
	}
	month, _ := strconv.Atoi(mm) // pas d'erreur possible : on a vérifié les chiffres
	year, _ := strconv.Atoi(aa)
	if month < 1 || month > 12 {
		return ErrCardExpiry
	}
	year += 2000 // "27" → 2027

	if year < now.Year() || (year == now.Year() && month < int(now.Month())) {
		return ErrCardExpired
	}
	return nil
}

// normalizeNumber retire les espaces qu'on tape souvent entre les groupes.
func normalizeNumber(number string) string {
	return strings.ReplaceAll(number, " ", "")
}

// onlyDigits indique si s est non vide et ne contient que des chiffres 0-9.
func onlyDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
