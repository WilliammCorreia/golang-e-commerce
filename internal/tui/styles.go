package tui

import (
	"image/color"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"e-commerce/internal/model"
)

// La palette de WYV Boutique : les violets et roses de Charm, plus notre jaune.
var (
	violet  = lipgloss.Color("#7D56F4")
	indigo  = lipgloss.Color("#5A56E0")
	rose    = lipgloss.Color("#FF5FD2")
	fuchsia = lipgloss.Color("#EE6FF8")
	jaune   = lipgloss.Color("#ffd449")
	creme   = lipgloss.Color("#FFFDF5")
	gris    = lipgloss.Color("#8B85A8")
	nuit    = lipgloss.Color("#2B1F4D")
	vert    = lipgloss.Color("#50FA7B")
	rouge   = lipgloss.Color("#FF5555")
	bleu    = lipgloss.Color("#5FD7FF")
)

// Styles partagés par tous les écrans. Render ne modifie jamais un style,
// donc ces variables ne posent pas de souci avec plusieurs sessions SSH.
var (
	// styleTitre : le titre en haut des écrans qui n'utilisent pas page.
	styleTitre = lipgloss.NewStyle().Bold(true).Foreground(rose).MarginBottom(1)

	// styleSelection : la ligne sous le curseur, dans notre jaune.
	styleSelection = lipgloss.NewStyle().Bold(true).Foreground(jaune)

	// styleTexte : le texte normal, et styleAide : le rappel des touches.
	styleTexte = lipgloss.NewStyle().Foreground(creme)
	styleAide  = lipgloss.NewStyle().Foreground(gris).Italic(true)

	// styleEtiquette : le nom d'une information, comme "Total" ou "Carte".
	styleEtiquette = lipgloss.NewStyle().Foreground(fuchsia).Bold(true)

	// styleErreur et styleSucces : le message affiché après une action.
	styleErreur = lipgloss.NewStyle().Foreground(rouge).Bold(true)
	styleSucces = lipgloss.NewStyle().Foreground(vert).Bold(true)

	// styleCadre : le cadre de chaque écran, avec une bordure en dégradé.
	styleCadre = lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).
			BorderForegroundBlend(violet, rose, jaune, rose, violet).
			Padding(1, 4)

	// styleCarte : un encadré plus discret pour mettre un contenu en valeur.
	styleCarte = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForegroundBlend(indigo, fuchsia, indigo).
			Padding(0, 2)
)

// degrade colore le texte lettre par lettre, d'une couleur à l'autre.
func degrade(texte string, couleurs ...color.Color) string {
	lettres := []rune(texte)
	teintes := lipgloss.Blend1D(len(lettres), couleurs...)
	var s strings.Builder
	for i, lettre := range lettres {
		s.WriteString(lipgloss.NewStyle().Bold(true).Foreground(teintes[i]).Render(string(lettre)))
	}
	return s.String()
}

// logo est le nom de la boutique en grandes lettres, sur trois lignes.
var logo = []string{
	"█   █ █ █ █   █   █▀▄ █▀█ █ █ ▀█▀ █ █▀█ █ █ █▀▀",
	"█ █ █ ▀█▀  █ █    █▀▄ █ █ █ █  █  █ █ █ █ █ █▀ ",
	"▀▄▀▄▀  ▀    ▀     ▀▀  ▀▀▀ ▀▀▀  ▀  ▀ ▀▀▚ ▀▀▀ ▀▀▀",
}

// banniere affiche le grand logo et les deux phrases d'accroche du menu.
func banniere() string {
	lignes := []string{degrade("✦ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ ✦", violet, rose, jaune), ""}
	for _, ligne := range logo {
		lignes = append(lignes, degrade(ligne, violet, fuchsia, rose, jaune))
	}
	lignes = append(lignes, "",
		degrade("☼ Votre boutique universelle préférée ! ☼", jaune, rose),
		styleAide.Render("► Trouvez tout ce que vous recherchez dans notre catalogue ◄"),
		"",
		degrade("✦ ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ ✦", jaune, rose, violet))
	return lipgloss.JoinVertical(lipgloss.Center, lignes...)
}

// page assemble un écran : le nom de la boutique, un titre, le contenu et l'aide.
func page(titre, contenu, aide string) tea.View {
	s := lipgloss.JoinVertical(lipgloss.Left,
		degrade("✦ WYV BOUTIQUE ✦", violet, rose, jaune),
		"",
		degrade("◆ "+titre, rose, fuchsia, violet),
		degrade("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━", violet, nuit),
		"",
		contenu,
		"",
		styleAide.Render(aide),
	)
	return tea.NewView(styleCadre.Render(s))
}

// badgeStatut affiche le statut d'une commande dans une pastille de couleur.
func badgeStatut(statut model.OrderStatus) string {
	couleur := gris
	switch statut {
	case model.StatusPending:
		couleur = jaune
	case model.StatusPaid:
		couleur = vert
	case model.StatusShipping:
		couleur = bleu
	case model.StatusDelivered:
		couleur = fuchsia
	case model.StatusCancelled:
		couleur = rouge
	}
	return lipgloss.NewStyle().Bold(true).Foreground(nuit).Background(couleur).Padding(0, 1).Render(statut.Label())
}

// stylesTableau donne nos couleurs au tableau de bubbles.
func stylesTableau() table.Styles {
	return table.Styles{
		Header:   lipgloss.NewStyle().Bold(true).Foreground(fuchsia).Padding(0, 1),
		Cell:     lipgloss.NewStyle().Padding(0, 1),
		Selected: lipgloss.NewStyle().Bold(true).Foreground(jaune).Background(nuit),
	}
}
