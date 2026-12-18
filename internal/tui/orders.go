package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"e-commerce/internal/apiclient"
	"e-commerce/internal/model"
)

// commandesMsg arrive quand l'API a répondu avec la liste des commandes.
type commandesMsg struct {
	commandes []model.Order
	err       error
}

// chargerCommandes appelle l'API en arrière-plan, sans bloquer l'écran.
// lister est api.ListOrders pour le client et api.AdminListOrders pour l'admin.
func chargerCommandes(lister func() ([]model.Order, error)) tea.Cmd {
	return func() tea.Msg {
		commandes, err := lister()
		return commandesMsg{commandes, err}
	}
}

// ordersModel est l'écran "Mes commandes" : la liste, puis le détail d'une commande.
type ordersModel struct {
	api        *apiclient.Client
	tableau    table.Model
	commandes  []model.Order
	detail     bool // true quand on regarde la commande sélectionnée
	chargement bool
	err        error
}

// newOrders crée l'écran des commandes du client.
func newOrders(api *apiclient.Client) tea.Model {
	return ordersModel{api: api, chargement: true}
}

// Init demande la liste des commandes dès l'ouverture de l'écran.
func (m ordersModel) Init() tea.Cmd {
	return chargerCommandes(m.api.ListOrders)
}

// Update reçoit la réponse de l'API et gère les touches.
func (m ordersModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case commandesMsg:
		m.chargement = false
		m.err = msg.err
		m.commandes = msg.commandes
		m.tableau = tableauCommandes(msg.commandes, false)
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "q":
			if m.detail { // du détail, on revient d'abord à la liste
				m.detail = false
				return m, nil
			}
			return m, Back
		case "enter":
			m.detail = len(m.commandes) > 0
			return m, nil
		case "r":
			m.chargement = true
			return m, chargerCommandes(m.api.ListOrders)
		}
	}

	if len(m.commandes) == 0 || m.detail {
		return m, nil
	}
	var cmd tea.Cmd
	m.tableau, cmd = m.tableau.Update(msg) // le tableau gère les flèches
	return m, cmd
}

// View affiche le chargement, l'erreur, la liste ou le détail.
func (m ordersModel) View() tea.View {
	titre := "Mes commandes"
	switch {
	case m.chargement:
		return page(titre, styleTexte.Render("Chargement de vos commandes..."), "Échap retour")
	case m.err != nil:
		return page(titre, styleErreur.Render("✗ "+texteErreur(m.err)), "r réessayer • Échap retour")
	case len(m.commandes) == 0:
		return page(titre, styleTexte.Render("Vous n'avez pas encore passé de commande."), "Échap retour")
	case m.detail:
		commande := m.commandes[m.tableau.Cursor()]
		return page("Commande "+commande.ID, detailCommande(commande), "Échap retour à la liste")
	}
	return page(titre, m.tableau.View(), "↑/↓ choisir • Entrée voir le détail • r actualiser • Échap retour")
}

// tableauCommandes construit le tableau bubbles à partir des commandes.
// avecClient ajoute la colonne de l'email, pour l'admin.
func tableauCommandes(commandes []model.Order, avecClient bool) table.Model {
	colonnes := []table.Column{{Title: "Référence", Width: 12}, {Title: "Date", Width: 18}}
	if avecClient {
		colonnes = append(colonnes, table.Column{Title: "Client", Width: 24})
	}
	colonnes = append(colonnes, table.Column{Title: "Statut", Width: 22}, table.Column{Title: "Total", Width: 12})

	lignes := []table.Row{}
	for _, c := range commandes {
		ligne := table.Row{c.ID, dateFr(c.CreatedAt)}
		if avecClient {
			ligne = append(ligne, c.UserEmail)
		}
		ligne = append(ligne, c.Status.Label(), formatEuros(c.Total()))
		lignes = append(lignes, ligne)
	}

	largeur := 0
	for _, colonne := range colonnes {
		largeur += colonne.Width + 2 // chaque cellule a une marge de chaque côté
	}

	return table.New(
		table.WithColumns(colonnes),
		table.WithRows(lignes),
		table.WithFocused(true),
		table.WithWidth(largeur),
		table.WithHeight(min(len(lignes), 10)+1), // 10 lignes visibles au plus, plus l'en-tête
		table.WithStyles(stylesTableau()),
	)
}

// detailCommande met en forme une commande : son statut, ses lignes et son total.
func detailCommande(c model.Order) string {
	var s strings.Builder
	s.WriteString(badgeStatut(c.Status) + "  " + styleTexte.Render("passée le "+dateFr(c.CreatedAt)) + "\n")
	if c.UserEmail != "" {
		s.WriteString(styleEtiquette.Render("Client  ") + styleTexte.Render(c.UserEmail) + "\n")
	}
	if c.CardLast4 != "" {
		s.WriteString(styleEtiquette.Render("Carte   ") + styleTexte.Render("•••• •••• •••• "+c.CardLast4) + "\n")
	}
	if c.CancelReason != "" {
		s.WriteString(styleEtiquette.Render("Raison  ") + styleErreur.Render(c.CancelReason) + "\n")
	}

	var lignes strings.Builder
	for _, item := range c.Items {
		sousTotal := item.UnitPriceTTC * int64(item.Quantity)
		lignes.WriteString(fmt.Sprintf("%2d × %-28s %10s %11s\n", item.Quantity, item.Name, formatEuros(item.UnitPriceTTC), formatEuros(sousTotal)))
	}
	lignes.WriteString(styleAide.Render("Livraison gratuite"))
	s.WriteString("\n" + styleCarte.Render(styleTexte.Render(lignes.String())) + "\n\n")

	s.WriteString(styleEtiquette.Render("Total TTC  ") + styleSelection.Render(formatEuros(c.Total())))
	return s.String()
}
