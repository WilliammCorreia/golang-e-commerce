package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// NavigateMsg demande d'afficher un autre écran.
type NavigateMsg struct {
	Screen tea.Model
}

// BackMsg demande de revenir au menu principal.
type BackMsg struct{}

// Navigate renvoie la commande qui ouvre l'écran s.
// Un écran l'utilise ainsi : return m, Navigate(nouvelEcran).
func Navigate(s tea.Model) tea.Cmd {
	// Une tea.Cmd est une fonction qui renvoie un message à Update.
	return func() tea.Msg {
		return NavigateMsg{Screen: s}
	}
}

// Back ramène au menu principal. Comme tea.Quit, c'est déjà une tea.Cmd :
// un écran écrit simplement return m, Back.
func Back() tea.Msg {
	return BackMsg{}
}

// app est le modèle racine : il garde le menu et l'écran ouvert,
// et transmet chaque message à celui qui est affiché.
type app struct {
	menu    tea.Model // le menu principal
	courant tea.Model // l'écran ouvert, nil quand on est sur le menu
	largeur int       // taille du terminal, pour centrer l'écran
	hauteur int
}

// newApp crée l'application, qui démarre sur le menu.
func newApp(menu tea.Model) app {
	return app{menu: menu}
}

// Init lance la commande de démarrage du menu, s'il en a une.
func (a app) Init() tea.Cmd {
	return a.menu.Init()
}

// Update gère la navigation, puis passe le message à l'écran affiché.
func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg: // envoyé au démarrage et à chaque redimensionnement
		a.largeur, a.hauteur = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" { // marche partout, même dans un formulaire
			return a, tea.Quit
		}
	case NavigateMsg:
		a.courant = msg.Screen
		return a, a.courant.Init() // le nouvel écran peut lancer un chargement
	case BackMsg:
		a.courant = nil
		return a, nil
	}

	// Les autres messages vont à l'écran affiché, qui renvoie sa nouvelle version.
	var cmd tea.Cmd
	if a.courant == nil {
		a.menu, cmd = a.menu.Update(msg)
	} else {
		a.courant, cmd = a.courant.Update(msg)
	}
	return a, cmd
}

// View affiche l'écran courant en plein écran, centré dans le terminal.
func (a app) View() tea.View {
	var v tea.View
	if a.courant == nil {
		v = a.menu.View()
	} else {
		v = a.courant.View()
	}
	if a.largeur > 0 {
		v.Content = lipgloss.Place(a.largeur, a.hauteur, lipgloss.Center, lipgloss.Center, v.Content)
	}
	v.AltScreen = true // réglé ici une fois pour tous les écrans
	return v
}
