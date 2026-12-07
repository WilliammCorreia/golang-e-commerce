package tui

import (
	tea "charm.land/bubbletea/v2"

	"e-commerce/internal/apiclient"
)

// NewAdminModel crée l'application admin, sur le même principe que NewClientModel.
func NewAdminModel(api *apiclient.Client) tea.Model {
	_ = api // servira dès qu'un vrai écran sera branché

	menu := newMenu("Administration", []entree{
		{"Gérer les produits", func() tea.Model { return newBientot("Gérer les produits") }},
		{"Gérer les commandes", func() tea.Model { return newBientot("Gérer les commandes") }},
		{"Gérer les utilisateurs", func() tea.Model { return newBientot("Gérer les utilisateurs") }},
		{"Quitter", nil},
	})
	return newApp(menu)
}
