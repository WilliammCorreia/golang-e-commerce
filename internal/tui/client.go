package tui

import (
	tea "charm.land/bubbletea/v2"

	"e-commerce/internal/apiclient"
)

// NewClientModel crée l'application client : l'écran de connexion, puis
// un menu dont chaque entrée ouvre un écran.
func NewClientModel(api *apiclient.Client) tea.Model {
	menu := newMenu("Bienvenue dans notre boutique ♥", []entree{
		{"Rechercher un produit", func() tea.Model { return newRecherche(api) }},
		{"Mon panier", func() tea.Model { return newPanier(api) }},
		{"Payer mon panier", func() tea.Model { return newPayment(api) }},
		{"Mes commandes", func() tea.Model { return newOrders(api) }},
		{"Quitter", nil},
	})
	return newAuth(api, false, func() tea.Model { return newApp(menu) })
}
