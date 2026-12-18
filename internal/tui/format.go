package tui

import "time"

// dateFr affiche une date à la française, à l'heure de l'ordinateur.
func dateFr(t time.Time) string {
	return t.Local().Format("02/01/2006 à 15:04")
}
