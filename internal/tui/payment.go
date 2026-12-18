package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"e-commerce/internal/apiclient"
	"e-commerce/internal/model"
)

// paiementMsg arrive quand l'API a répondu à la demande de paiement.
type paiementMsg struct {
	commande model.Order
	err      error
}

// panierAPayerMsg arrive quand l'API a renvoyé le panier à payer.
type panierAPayerMsg struct {
	panier model.Cart
	err    error
}

// chargerPanierAPayer lit le panier du client pour l'afficher avant la carte.
func chargerPanierAPayer(api *apiclient.Client) tea.Cmd {
	return func() tea.Msg {
		panier, err := api.Cart()
		return panierAPayerMsg{panier, err}
	}
}

// payer envoie la carte à l'API en arrière-plan.
func payer(api *apiclient.Client, carte model.Card) tea.Cmd {
	return func() tea.Msg {
		commande, err := api.PayCart(carte)
		return paiementMsg{commande, err}
	}
}

// paymentModel est l'écran de paiement : un formulaire huh, puis le résultat.
type paymentModel struct {
	api      *apiclient.Client
	panier   *model.Cart  // nil tant que le panier n'est pas chargé
	carte    *model.Card  // pointeur : le formulaire écrit dedans pendant la saisie
	form     *huh.Form    // le formulaire en cours
	envoi    bool         // true pendant l'appel à l'API
	commande *model.Order // la commande créée, quand le paiement a réussi
	err      error
}

// newPayment crée l'écran de paiement du panier.
func newPayment(api *apiclient.Client) tea.Model {
	carte := &model.Card{}
	return paymentModel{api: api, carte: carte, form: formulaireCarte(carte)}
}

// formulaireCarte construit les trois champs. Chaque champ est vérifié avec les
// fonctions de model, les mêmes que celles de l'API.
func formulaireCarte(carte *model.Card) *huh.Form {
	return huh.NewForm(huh.NewGroup(
		huh.NewInput().
			Title("Numéro de carte").
			Placeholder("4242 4242 4242 4242").
			Value(&carte.Number).
			Validate(model.CheckNumber),
		huh.NewInput().
			Title("Date d'expiration").
			Placeholder("MM/AA").
			CharLimit(5).
			Value(&carte.Expiry).
			Validate(func(s string) error { return model.CheckExpiry(s, time.Now()) }),
		huh.NewInput().
			Title("CVC").
			Placeholder("123").
			CharLimit(3).
			EchoMode(huh.EchoModePassword). // masqué comme un mot de passe
			Value(&carte.CVC).
			Validate(model.CheckCVC),
	)).WithTheme(huh.ThemeFunc(huh.ThemeCharm)).WithWidth(46).WithShowHelp(false)
}

// Init démarre le formulaire et charge le panier en même temps.
func (m paymentModel) Init() tea.Cmd {
	return tea.Batch(m.form.Init(), chargerPanierAPayer(m.api))
}

// Update fait avancer le formulaire, puis lance le paiement quand il est rempli.
func (m paymentModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case panierAPayerMsg:
		m.err = msg.err
		m.panier = &msg.panier
		return m, nil
	case paiementMsg:
		m.envoi = false
		m.err = msg.err
		if msg.err == nil {
			m.commande = &msg.commande
		}
		*m.carte = model.Card{} // on efface la carte dès qu'on n'en a plus besoin
		return m, nil
	case tea.KeyPressMsg:
		switch {
		case msg.String() == "esc":
			return m, Back
		case m.commande != nil && msg.String() == "enter":
			return m, Back
		case m.err != nil && msg.String() == "enter": // on recommence la saisie
			m.err = nil
			m.form = formulaireCarte(m.carte)
			return m, tea.Batch(m.form.Init(), chargerPanierAPayer(m.api))
		}
	}

	if m.envoi || m.commande != nil || m.err != nil || m.panier == nil || len(m.panier.Items) == 0 {
		return m, nil
	}

	// huh renvoie son propre type : on récupère le formulaire avec une assertion de type.
	form, cmd := m.form.Update(msg)
	if f, ok := form.(*huh.Form); ok {
		m.form = f
	}
	if m.form.State == huh.StateCompleted {
		m.envoi = true
		return m, payer(m.api, *m.carte)
	}
	return m, cmd
}

// View affiche le formulaire, l'attente, l'erreur ou la confirmation.
func (m paymentModel) View() tea.View {
	titre := "Paiement du panier"
	switch {
	case m.envoi:
		return page(titre, styleTexte.Render("Paiement en cours..."), "")
	case m.err != nil:
		return page(titre, styleErreur.Render("✗ Paiement refusé : "+texteErreur(m.err)), "Entrée réessayer • Échap retour")
	case m.commande != nil:
		contenu := styleSucces.Render("✓ Paiement accepté, merci pour votre commande !") + "\n\n" +
			detailCommande(*m.commande)
		return page("Commande "+m.commande.ID, contenu, "Entrée retour au menu")
	case m.panier == nil:
		return page(titre, styleTexte.Render("Chargement de votre panier..."), "Échap retour")
	case len(m.panier.Items) == 0:
		return page(titre, styleTexte.Render("Votre panier est vide : ajoutez des produits avant de payer."), "Échap retour")
	}
	contenu := resumePanier(*m.panier) + "\n\n" +
		styleAide.Render("Livraison gratuite • aucune carte n'est enregistrée") + "\n\n" + m.form.View()
	return page(titre, contenu, "Entrée champ suivant • Maj+Tab champ précédent • Échap annuler")
}

// resumePanier affiche les produits du panier et le total à payer.
func resumePanier(panier model.Cart) string {
	var lignes strings.Builder
	for _, item := range panier.Items {
		lignes.WriteString(fmt.Sprintf("%2d × %-28s %11s\n", item.Quantity, item.Name, formatEuros(item.Total())))
	}
	lignes.WriteString(styleEtiquette.Render("Total à payer  ") + styleSelection.Render(formatEuros(panier.Total())))
	return styleCarte.Render(styleTexte.Render(lignes.String()))
}
