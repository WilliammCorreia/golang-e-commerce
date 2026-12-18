package tui

import tea "charm.land/bubbletea/v2"

// bientotModel est un écran provisoire, en attendant le vrai écran.
type bientotModel struct {
	titre string
}

// newBientot crée l'écran provisoire avec son titre.
func newBientot(titre string) tea.Model {
	return bientotModel{titre: titre}
}

// Init : rien à charger.
func (m bientotModel) Init() tea.Cmd { return nil }

// Update : Échap ou q ramène au menu.
func (m bientotModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc", "q":
			return m, Back
		}
	}
	return m, nil
}

// View affiche le titre et un message d'attente.
func (m bientotModel) View() tea.View {
	return page(m.titre, styleTexte.Render("Bientôt disponible."), "Échap retour au menu")
}
