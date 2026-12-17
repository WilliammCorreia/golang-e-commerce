package tui

import (
	"errors"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"e-commerce/internal/apiclient"
	"e-commerce/internal/model"
)

// etapePanier dit ce qu'affiche l'écran du panier.
type etapePanier int

const (
	panierListe    etapePanier = iota // le tableau et le total
	panierAjout                       // formulaire « ajouter un produit »
	panierQuantite                    // formulaire « modifier la quantité »
	panierRetrait                     // demande de confirmation
	panierAttente                     // un appel à l'API est en cours
)

// Résultats des appels à l'API.
type (
	panierChargeMsg struct {
		panier model.Cart
		err    error
	}
	panierActionMsg struct {
		texte string // le message à afficher si tout s'est bien passé
		err   error
	}
)

// panierModel est l'écran client « Mon panier ». Le panier est celui du compte
// connecté : l'API le retrouve grâce au jeton, il n'y a pas d'identifiant.
type panierModel struct {
	api     *apiclient.Client
	table   table.Model
	panier  model.Cart
	etape   etapePanier
	form    *huh.Form
	cible   model.CartItem // la ligne dont on change la quantité ou qu'on retire
	message string
	erreur  bool
}

// newPanier crée l'écran. Init lance le chargement du panier.
func newPanier(api *apiclient.Client) panierModel {
	styles := table.DefaultStyles()
	styles.Selected = styleSelection

	t := table.New(
		table.WithColumns([]table.Column{
			{Title: "Réf.", Width: 11},
			{Title: "Produit", Width: 26},
			{Title: "Prix unit. TTC", Width: 15},
			{Title: "Quantité", Width: 9},
			{Title: "Total TTC", Width: 12},
		}),
		table.WithFocused(true),
		table.WithWidth(73), // obligatoire en v2 : sans largeur, les lignes ne s'affichent pas
		table.WithHeight(10),
		table.WithStyles(styles),
	)
	return panierModel{api: api, table: t, etape: panierAttente}
}

// Init charge le panier dès l'ouverture de l'écran.
func (m panierModel) Init() tea.Cmd {
	return m.charger()
}

// charger renvoie la commande qui lit le panier du client connecté.
func (m panierModel) charger() tea.Cmd {
	api := m.api
	return func() tea.Msg {
		panier, err := api.Cart()
		return panierChargeMsg{panier: panier, err: err}
	}
}

// action lance appel en arrière-plan. S'il réussit, il renvoie le texte à
// afficher ; sinon l'erreur est montrée à l'écran.
func (m panierModel) action(appel func() (string, error)) tea.Cmd {
	return func() tea.Msg {
		texte, err := appel()
		return panierActionMsg{texte: texte, err: err}
	}
}

// Update gère les réponses de l'API, puis les touches selon l'étape.
func (m panierModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case panierChargeMsg:
		m.etape = panierListe
		if msg.err != nil {
			m.message, m.erreur = texteErreur(msg.err), true
			return m, nil
		}
		m.panier = msg.panier
		m.table.SetRows(lignesPanier(msg.panier.Items))
		return m, nil

	case panierActionMsg:
		if msg.err != nil {
			m.etape = panierListe
			m.message, m.erreur = texteErreur(msg.err), true
			return m, nil
		}
		m.message, m.erreur = msg.texte, false
		return m, m.charger() // le panier a changé : on le relit

	case tea.KeyPressMsg:
		switch m.etape {
		case panierListe:
			return m.toucheListe(msg)
		case panierAttente:
			return m, nil // on ignore les touches pendant un appel
		default:
			if msg.String() == "esc" { // un formulaire est ouvert : on l'abandonne
				m.etape = panierListe
				return m, nil
			}
		}
	}

	if m.etape == panierListe || m.etape == panierAttente {
		return m, nil
	}

	// Un formulaire est ouvert : même méthode que dans users.go.
	form, cmd := m.form.Update(msg)
	m.form = form.(*huh.Form)
	if m.form.State == huh.StateCompleted {
		return m.valider()
	}
	return m, cmd
}

// toucheListe gère les touches quand le tableau est affiché.
func (m panierModel) toucheListe(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.message = ""
	it, ok := m.selection()

	// Nos touches passent avant le tableau : sinon « e » le ferait défiler.
	switch msg.String() {
	case "esc", "q":
		return m, Back
	case "r":
		m.etape = panierAttente
		return m, m.charger()
	case "n":
		return m.ouvrir(panierAjout, model.CartItem{})
	case "enter", "e":
		if ok {
			return m.ouvrir(panierQuantite, it)
		}
	case "d":
		if ok {
			return m.ouvrir(panierRetrait, it)
		}
	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg) // flèches, pages…
		return m, cmd
	}
	return m, nil
}

// ouvrir affiche le formulaire de l'étape e, pour la ligne it.
func (m panierModel) ouvrir(e etapePanier, it model.CartItem) (tea.Model, tea.Cmd) {
	m.etape, m.cible = e, it
	switch e {
	case panierAjout:
		m.form = huh.NewForm(huh.NewGroup(
			champReferenceProduit(),
			champQuantite("1"),
		))
	case panierQuantite:
		m.form = huh.NewForm(huh.NewGroup(
			champQuantite(strconv.Itoa(it.Quantity)),
		))
	case panierRetrait:
		m.form = huh.NewForm(huh.NewGroup(
			huh.NewConfirm().Key("ok").Title("Retirer " + it.Name + " du panier ?").
				Affirmative("Retirer").Negative("Annuler"),
		))
	}
	m.form = m.form.WithWidth(50)
	return m, m.form.Init()
}

// valider envoie à l'API le formulaire qui vient d'être rempli.
func (m panierModel) valider() (tea.Model, tea.Cmd) {
	api, cible, etape := m.api, m.cible, m.etape

	if etape == panierRetrait {
		m.etape = panierListe
		if !m.form.GetBool("ok") { // « Annuler »
			return m, nil
		}
		m.etape = panierAttente
		return m, m.action(func() (string, error) {
			if _, err := api.RemoveFromCart(cible.ProductID); err != nil {
				return "", err
			}
			return "Produit " + cible.Name + " retiré du panier.", nil
		})
	}

	quantite, err := parseQuantite(m.form.GetString("quantity"))
	if err != nil {
		m.etape = panierListe
		m.message, m.erreur = err.Error(), true
		return m, nil
	}
	m.etape = panierAttente

	if etape == panierAjout {
		// Les références sont en majuscules (PDT-7D2K8N) : on corrige la saisie.
		reference := strings.ToUpper(strings.TrimSpace(m.form.GetString("product_id")))
		return m, m.action(func() (string, error) {
			if _, err := api.AddToCart(reference, quantite); err != nil {
				return "", err
			}
			return "Produit " + reference + " ajouté au panier.", nil
		})
	}
	return m, m.action(func() (string, error) {
		if _, err := api.SetCartQuantity(cible.ProductID, quantite); err != nil {
			return "", err
		}
		return "Quantité de " + cible.ProductID + " mise à jour.", nil
	})
}

// View affiche le tableau et le total, ou le formulaire ouvert.
func (m panierModel) View() tea.View {
	s := styleTitre.Render("Mon panier") + "\n"
	aide := "↑/↓ choisir • Entrée modifier la quantité • n ajouter\nd retirer • r recharger • Échap menu"
	switch m.etape {
	case panierListe:
		if len(m.panier.Items) == 0 {
			s += "Votre panier est vide.\n"
		} else {
			s += m.table.View() + "\n"
		}
		s += "\n" + styleSelection.Render("Total TTC : "+formatEuros(m.panier.Total())) +
			"  (livraison gratuite)\n"
		if m.panier.ID != "" {
			s += styleAide.Render("Panier "+m.panier.ID) + "\n"
		}
	case panierAttente:
		s += "Un instant…\n"
		aide = ""
	default:
		s += m.form.View() + "\n"
		aide = "Échap annuler"
	}
	s += vueMessage(m.message, m.erreur)
	if aide != "" {
		s += "\n" + styleAide.Render(aide)
	}
	return tea.NewView(styleCadre.Render(s))
}

// selection renvoie la ligne sous le curseur ; ok vaut false si le panier est vide.
func (m panierModel) selection() (it model.CartItem, ok bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.panier.Items) {
		return model.CartItem{}, false
	}
	return m.panier.Items[i], true
}

// lignesPanier transforme les lignes du panier en lignes de tableau (des chaînes).
// Un produit désindexé par l'admin est signalé dans la colonne du nom.
func lignesPanier(items []model.CartItem) []table.Row {
	rows := make([]table.Row, 0, len(items))
	for _, it := range items {
		nom := it.Name
		if !it.Available {
			nom += " (indisponible)"
		}
		rows = append(rows, table.Row{
			it.ProductID, nom,
			formatEuros(it.UnitPriceTTC),
			strconv.Itoa(it.Quantity),
			formatEuros(it.Total()),
		})
	}
	return rows
}

// champReferenceProduit crée le champ où le client saisit la référence d'un
// produit, par exemple PDT-7D2K8N.
func champReferenceProduit() *huh.Input {
	return huh.NewInput().Key("product_id").Title("Référence du produit").
		Placeholder("PDT-7D2K8N").Validate(obligatoire)
}

// champQuantite crée le champ de la quantité, prérempli avec valeur.
func champQuantite(valeur string) *huh.Input {
	return huh.NewInput().Key("quantity").Title("Quantité").Value(&valeur).
		Validate(func(s string) error {
			_, err := parseQuantite(s)
			return err
		})
}

// parseQuantite convertit la quantité saisie. Elle doit être au moins 1 : pour
// retirer un produit du panier, on utilise « d ».
func parseQuantite(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 1 {
		return 0, errors.New("la quantité doit être au moins 1")
	}
	return n, nil
}
