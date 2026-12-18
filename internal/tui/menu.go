package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// entree est une ligne du menu : son libellé et la fonction qui crée l'écran.
// ouvrir vaut nil pour la ligne "Quitter".
type entree struct {
	libelle string
	ouvrir  func() tea.Model
}

// menuModel est le menu vertical, commun au client et à l'admin.
type menuModel struct {
	titre   string
	entrees []entree
	curseur int // ligne sélectionnée, la première par défaut
}

// newMenu crée un menu avec son titre et ses entrées.
func newMenu(titre string, entrees []entree) menuModel {
	return menuModel{titre: titre, entrees: entrees}
}

// Init : rien à charger au démarrage.
func (m menuModel) Init() tea.Cmd { return nil }

// Update déplace le curseur, ouvre l'écran choisi ou quitte.
func (m menuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg) // on ne réagit qu'aux touches
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "q":
		return m, tea.Quit
	case "up":
		if m.curseur > 0 {
			m.curseur--
		}
	case "down":
		if m.curseur < len(m.entrees)-1 {
			m.curseur++
		}
	case "enter":
		e := m.entrees[m.curseur]
		if e.ouvrir == nil { // la ligne "Quitter"
			return m, tea.Quit
		}
		return m, Navigate(e.ouvrir())
	}
	return m, nil
}

// View affiche la bannière, le titre, les lignes du menu et l'aide.
func (m menuModel) View() tea.View {
	lignes := []string{banniere(), "", degrade(m.titre, rose, fuchsia, violet), ""}
	for i, e := range m.entrees {
		if i == m.curseur {
			lignes = append(lignes, styleSelection.Render("❯ "+e.libelle+" ❮"))
		} else {
			lignes = append(lignes, styleTexte.Render(e.libelle))
		}
	}
	lignes = append(lignes, "", styleAide.Render("↑/↓ se déplacer • Entrée valider • q quitter"))
	return tea.NewView(styleCadre.Render(lipgloss.JoinVertical(lipgloss.Center, lignes...)))
}
