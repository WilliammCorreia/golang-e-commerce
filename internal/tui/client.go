package tui

import (
	tea "charm.land/bubbletea/v2"

	"e-commerce/internal/apiclient"
)

// NewClientModel crée l'application client : l'écran de connexion, puis
// un menu dont chaque entrée ouvre un écran.
// Pour brancher un écran, on remplace son newBientot par le vrai constructeur.
func NewClientModel(api *apiclient.Client) tea.Model {
	menu := newMenu("Bienvenue dans notre boutique ♥", []entree{
		{"Rechercher un produit", func() tea.Model { return newBientot("Rechercher un produit") }},
		{"Mon panier", func() tea.Model { return newBientot("Mon panier") }},
		{"Mes commandes", func() tea.Model { return newBientot("Mes commandes") }},
		{"Quitter", nil},
	})
	return newAuth(api, false, func() tea.Model { return newApp(menu) })
}
