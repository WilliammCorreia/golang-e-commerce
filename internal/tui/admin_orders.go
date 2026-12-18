package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"e-commerce/internal/apiclient"
	"e-commerce/internal/model"
)

// statutMsg arrive quand l'API a répondu au changement de statut.
type statutMsg struct {
	commande model.Order
	err      error
}

// changerStatut envoie le nouveau statut à l'API en arrière-plan.
func changerStatut(api *apiclient.Client, id string, choix model.StatusUpdate) tea.Cmd {
	return func() tea.Msg {
		commande, err := api.AdminUpdateOrderStatus(id, choix.Status, choix.Reason)
		return statutMsg{commande, err}
	}
}

// commandeCreeeMsg arrive quand l'API a répondu à la création d'une commande.
type commandeCreeeMsg struct {
	commande model.Order
	err      error
}

// nouvelleCommande garde ce que l'admin tape dans le formulaire de création.
type nouvelleCommande struct {
	email    string
	produits string // ex. "PDT-CLAVIE x2, PDT-SOURIS"
}

// creerCommande envoie la nouvelle commande à l'API en arrière-plan.
func creerCommande(api *apiclient.Client, saisie nouvelleCommande) tea.Cmd {
	return func() tea.Msg {
		items, err := parseProduits(saisie.produits)
		if err != nil {
			return commandeCreeeMsg{err: err}
		}
		req := model.AdminOrderRequest{UserEmail: strings.TrimSpace(saisie.email), Items: items}
		commande, err := api.AdminCreateOrder(req)
		return commandeCreeeMsg{commande, err}
	}
}

// parseProduits lit une saisie comme "PDT-CLAVIE x2, PDT-SOURIS" (quantité 1 par défaut).
func parseProduits(saisie string) ([]model.CartItemRequest, error) {
	items := []model.CartItemRequest{}
	for _, morceau := range strings.Split(saisie, ",") {
		champs := strings.Fields(morceau) // découpe sur les espaces
		if len(champs) == 0 {
			continue
		}
		if len(champs) > 2 {
			return nil, errors.New("format attendu : PDT-CLAVIE x2, PDT-SOURIS")
		}
		item := model.CartItemRequest{ProductID: strings.ToUpper(champs[0]), Quantity: 1}
		if len(champs) == 2 {
			n, err := strconv.Atoi(strings.TrimPrefix(strings.ToLower(champs[1]), "x"))
			if err != nil || n < 1 {
				return nil, fmt.Errorf("quantité invalide pour %s", item.ProductID)
			}
			item.Quantity = n
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return nil, errors.New("ajoutez au moins un produit")
	}
	return items, nil
}

// formulaireCreation demande l'email du client et les produits à commander.
func formulaireCreation(saisie *nouvelleCommande) *huh.Form {
	return huh.NewForm(huh.NewGroup(
		huh.NewInput().
			Title("Email du client").
			Placeholder("alice@example.com").
			Value(&saisie.email).
			Validate(obligatoire),
		huh.NewInput().
			Title("Produits").
			Description("Références et quantités, séparées par des virgules").
			Placeholder("PDT-CLAVIE x2, PDT-SOURIS").
			Value(&saisie.produits).
			Validate(func(s string) error {
				_, err := parseProduits(s)
				return err
			}),
	)).WithTheme(huh.ThemeFunc(huh.ThemeCharm)).WithWidth(56).WithShowHelp(false)
}

// adminOrdersModel est l'écran admin : toutes les commandes, le détail,
// le changement de statut et la création d'une commande.
type adminOrdersModel struct {
	api        *apiclient.Client
	tableau    table.Model
	commandes  []model.Order
	detail     bool
	form       *huh.Form           // nil tant qu'on ne change pas de statut
	choix      *model.StatusUpdate // rempli par le formulaire de statut
	creation   bool                // true quand le formulaire ouvert est celui de création
	saisie     *nouvelleCommande   // rempli par le formulaire de création
	message    string              // confirmation de la dernière action
	erreur     bool                // true si message est une erreur
	chargement bool
	err        error
}

// newAdminOrders crée l'écran de gestion des commandes.
func newAdminOrders(api *apiclient.Client) tea.Model {
	return adminOrdersModel{api: api, chargement: true}
}

// Init demande toutes les commandes dès l'ouverture de l'écran.
func (m adminOrdersModel) Init() tea.Cmd {
	return chargerCommandes(m.api.AdminListOrders)
}

// formulaireStatut propose les cinq statuts et une raison, obligatoire pour annuler.
func formulaireStatut(choix *model.StatusUpdate) *huh.Form {
	statuts := []model.OrderStatus{model.StatusPending, model.StatusPaid, model.StatusShipping, model.StatusDelivered, model.StatusCancelled}
	options := []huh.Option[model.OrderStatus]{}
	for _, s := range statuts {
		options = append(options, huh.NewOption(s.Label(), s))
	}

	return huh.NewForm(huh.NewGroup(
		huh.NewSelect[model.OrderStatus]().
			Title("Nouveau statut").
			Options(options...).
			Value(&choix.Status),
		huh.NewInput().
			Title("Raison").
			Description("Obligatoire pour une annulation").
			Value(&choix.Reason).
			Validate(func(raison string) error {
				if choix.Status == model.StatusCancelled && strings.TrimSpace(raison) == "" {
					return errors.New("indiquez la raison de l'annulation")
				}
				return nil
			}),
	)).WithTheme(huh.ThemeFunc(huh.ThemeCharm)).WithWidth(46).WithShowHelp(false)
}

// Update reçoit les réponses de l'API et gère les touches.
func (m adminOrdersModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case commandesMsg:
		position := m.tableau.Cursor() // on garde la ligne sélectionnée après un rechargement
		m.chargement = false
		m.err = msg.err
		m.commandes = msg.commandes
		m.tableau = tableauCommandes(msg.commandes, true)
		m.tableau.SetCursor(position)
		return m, nil
	case statutMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.message, m.erreur = "✓ "+msg.commande.ID+" est maintenant "+msg.commande.Status.Label(), false
		return m, chargerCommandes(m.api.AdminListOrders)
	case commandeCreeeMsg:
		if msg.err != nil {
			m.message, m.erreur = "✗ "+texteErreur(msg.err), true
			return m, nil
		}
		m.message, m.erreur = "✓ Commande "+msg.commande.ID+" créée pour "+msg.commande.UserEmail, false
		return m, chargerCommandes(m.api.AdminListOrders)
	case tea.KeyPressMsg:
		if m.form != nil {
			if msg.String() == "esc" { // on ferme le formulaire sans rien changer
				m.form = nil
				return m, nil
			}
			break // les autres touches vont au formulaire, plus bas
		}
		switch msg.String() {
		case "esc", "q":
			if m.detail {
				m.detail = false
				return m, nil
			}
			return m, Back
		case "enter":
			m.detail = len(m.commandes) > 0
			m.message = ""
			return m, nil
		case "n":
			if !m.detail {
				m.creation, m.message = true, ""
				m.saisie = &nouvelleCommande{}
				m.form = formulaireCreation(m.saisie)
				return m, m.form.Init()
			}
		case "s":
			if m.detail {
				m.choix = &model.StatusUpdate{Status: m.selection().Status}
				m.form = formulaireStatut(m.choix)
				return m, m.form.Init()
			}
		case "r":
			m.chargement = true
			m.err = nil
			return m, chargerCommandes(m.api.AdminListOrders)
		}
	}

	if m.form != nil {
		form, cmd := m.form.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.form = f
		}
		if m.form.State == huh.StateCompleted {
			m.form = nil
			if m.creation {
				m.creation = false
				return m, creerCommande(m.api, *m.saisie)
			}
			return m, changerStatut(m.api, m.selection().ID, *m.choix)
		}
		return m, cmd
	}

	if len(m.commandes) == 0 || m.detail {
		return m, nil
	}
	var cmd tea.Cmd
	m.tableau, cmd = m.tableau.Update(msg)
	return m, cmd
}

// selection renvoie la commande sous le curseur du tableau.
func (m adminOrdersModel) selection() model.Order {
	return m.commandes[m.tableau.Cursor()]
}

// View affiche le chargement, l'erreur, la liste, le détail ou le formulaire.
func (m adminOrdersModel) View() tea.View {
	titre := "Gestion des commandes"
	switch {
	case m.chargement:
		return page(titre, styleTexte.Render("Chargement des commandes..."), "Échap retour")
	case m.err != nil:
		return page(titre, styleErreur.Render("✗ "+texteErreur(m.err)), "r réessayer • Échap retour")
	case m.form != nil && m.creation:
		return page("Nouvelle commande", m.form.View(), "Entrée champ suivant • Échap annuler")
	case len(m.commandes) == 0:
		return page(titre, styleTexte.Render("Aucune commande pour le moment."), "n nouvelle commande • Échap retour")
	case m.form != nil:
		return page("Statut de "+m.selection().ID, m.form.View(), "↑/↓ choisir • Entrée valider • Échap annuler")
	case m.detail:
		contenu := detailCommande(m.selection())
		if m.message != "" {
			contenu = vueMessage(m.message, m.erreur) + "\n" + contenu
		}
		return page("Commande "+m.selection().ID, contenu, "s changer le statut • Échap retour à la liste")
	}
	contenu := m.tableau.View()
	if m.message != "" {
		contenu = vueMessage(m.message, m.erreur) + "\n" + contenu
	}
	return page(titre, contenu, "↑/↓ choisir • Entrée détail • n nouvelle commande • r actualiser • Échap retour")
}
