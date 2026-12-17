package tui

import (
	tea "charm.land/bubbletea/v2"

	"e-commerce/internal/apiclient"
)

// NewAdminModel crée l'application admin, sur le même principe que NewClientModel.
// Seul un compte administrateur passe l'écran de connexion.
func NewAdminModel(api *apiclient.Client) tea.Model {
	menu := newMenu("Administration", []entree{
		{"Gérer les produits", func() tea.Model { return newBientot("Gérer les produits") }},
		{"Gérer les commandes", func() tea.Model { return newBientot("Gérer les commandes") }},
		{"Gérer les utilisateurs", func() tea.Model { return newUsers(api) }},
		{"Quitter", nil},
	})
	return newAuth(api, true, func() tea.Model { return newApp(menu) })
}
