package tui

import "charm.land/lipgloss/v2"

// Styles partagés par tous les écrans. Render ne modifie jamais un style,
// donc ces variables ne posent pas de souci avec plusieurs sessions SSH.
var (
	// styleTitre : le titre en haut de chaque écran.
	styleTitre = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#ffd449")).
			MarginBottom(1)

	// styleSelection : la ligne sous le curseur.
	styleSelection = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#d70085"))

	// styleAide : le rappel des touches, en gris.
	styleAide = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#808080"))

	// styleErreur et styleSucces : le message affiché après une action.
	styleErreur = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555"))
	styleSucces = lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B"))

	// styleCadre : le cadre autour du contenu de chaque écran.
	styleCadre = lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).
			BorderForeground(lipgloss.Color("#e800dc")).
			Padding(1, 2)
)
