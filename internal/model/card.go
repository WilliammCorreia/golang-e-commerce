package model

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// Erreurs possibles à la validation d'une carte.
// L'API les reconnaît avec errors.Is pour afficher le bon message.
var (
	ErrCardNumber  = errors.New("numéro de carte invalide")
	ErrCardExpiry  = errors.New("date d'expiration invalide (format MM/AA)")
	ErrCardExpired = errors.New("carte expirée")
	ErrCardCVC     = errors.New("CVC invalide (3 chiffres)")
)

// Card est la carte saisie au paiement. On ne la stocke jamais :
// on garde seulement Last4.
type Card struct {
	Number string `json:"number"` // ex. "4242 4242 4242 4242", espaces acceptés
	Expiry string `json:"expiry"` // MM/AA, ex. "12/27"
	CVC    string `json:"cvc"`    // 3 chiffres
}

// Validate vérifie la carte et renvoie la première erreur trouvée, ou nil.
// now est un paramètre pour que les tests choisissent la date du jour.
func (c Card) Validate(now time.Time) error {
	if err := CheckNumber(c.Number); err != nil {
		return err
	}
	if err := CheckExpiry(c.Expiry, now); err != nil {
		return err
	}
	return CheckCVC(c.CVC)
}

// CheckNumber vérifie le numéro : 13 à 19 chiffres qui passent l'algorithme de Luhn.
func CheckNumber(number string) error {
	number = normalizeNumber(number)
	if len(number) < 13 || len(number) > 19 || !onlyDigits(number) || !LuhnValid(number) {
		return ErrCardNumber
	}
	return nil
}

// CheckCVC vérifie que le CVC fait exactement 3 chiffres.
func CheckCVC(cvc string) error {
	if len(cvc) != 3 || !onlyDigits(cvc) {
		return ErrCardCVC
	}
	return nil
}

// Last4 renvoie les 4 derniers chiffres, la seule partie de la carte qu'on garde.
func (c Card) Last4() string {
	number := normalizeNumber(c.Number)
	if len(number) < 4 {
		return number
	}
	return number[len(number)-4:]
}

// LuhnValid applique l'algorithme de Luhn : en partant de la droite, on double un
// chiffre sur deux (moins 9 si ça dépasse 9), et la somme doit finir par 0.
func LuhnValid(number string) bool {
	sum := 0
	double := false // le dernier chiffre n'est pas doublé
	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0') // '7' - '0' donne 7
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}
	return sum%10 == 0
}

// CheckExpiry vérifie le format MM/AA et que la carte n'est pas expirée.
// Une carte reste valable jusqu'à la fin de son mois.
func CheckExpiry(expiry string, now time.Time) error {
	mm, aa, ok := strings.Cut(expiry, "/") // "12/27" donne "12" et "27"
	if !ok || len(mm) != 2 || len(aa) != 2 || !onlyDigits(mm) || !onlyDigits(aa) {
		return ErrCardExpiry
	}
	month, _ := strconv.Atoi(mm) // ne peut pas échouer, on a vérifié les chiffres
	year, _ := strconv.Atoi(aa)
	if month < 1 || month > 12 {
		return ErrCardExpiry
	}
	year += 2000

	if year < now.Year() || (year == now.Year() && month < int(now.Month())) {
		return ErrCardExpired
	}
	return nil
}

// normalizeNumber retire les espaces entre les groupes de chiffres.
func normalizeNumber(number string) string {
	return strings.ReplaceAll(number, " ", "")
}

// onlyDigits indique si s n'est pas vide et ne contient que des chiffres.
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
