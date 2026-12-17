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

// etapeProduits dit ce qu'affiche l'écran des produits.
type etapeProduits int

const (
	produitsListe        etapeProduits = iota // le tableau
	produitsCreation                          // formulaire « nouveau produit »
	produitsModification                      // formulaire « modifier »
	produitsSuppression                       // demande de confirmation
	produitsAttente                           // un appel à l'API est en cours
)

// Résultats des appels à l'API.
type (
	produitsChargesMsg struct {
		produits []model.Product
		err      error
	}
	produitsActionMsg struct {
		texte string // le message à afficher si tout s'est bien passé
		err   error
	}
)

// produitsModel est l'écran admin « Gérer les produits ».
type produitsModel struct {
	api      *apiclient.Client
	table    table.Model
	produits []model.Product // dans le même ordre que les lignes du tableau
	etape    etapeProduits
	form     *huh.Form
	cible    model.Product // le produit modifié ou supprimé
	message  string
	erreur   bool
}

// newProduits crée l'écran. Init lance le chargement de la liste.
func newProduits(api *apiclient.Client) produitsModel {
	styles := table.DefaultStyles()
	styles.Selected = styleSelection

	t := table.New(
		table.WithColumns([]table.Column{
			{Title: "Réf.", Width: 11},
			{Title: "Nom", Width: 22},
			{Title: "Catégorie", Width: 12},
			{Title: "État", Width: 9},
			{Title: "Prix HT", Width: 10},
			{Title: "TVA", Width: 8},
			{Title: "Prix TTC", Width: 10},
		}),
		table.WithFocused(true),
		table.WithWidth(82),
		table.WithHeight(10),
		table.WithStyles(styles),
	)
	return produitsModel{api: api, table: t, etape: produitsAttente}
}

// Init charge la liste dès l'ouverture de l'écran.
func (m produitsModel) Init() tea.Cmd {
	return m.charger()
}

// charger renvoie la commande qui lit la liste des produits, désindexés compris.
func (m produitsModel) charger() tea.Cmd {
	api := m.api
	return func() tea.Msg {
		produits, err := api.ListAdminProducts()
		return produitsChargesMsg{produits: produits, err: err}
	}
}

// action lance appel en arrière-plan. S'il réussit, il renvoie le texte à
// afficher ; sinon l'erreur est montrée à l'écran.
func (m produitsModel) action(appel func() (string, error)) tea.Cmd {
	return func() tea.Msg {
		texte, err := appel()
		return produitsActionMsg{texte: texte, err: err}
	}
}

// Update gère les réponses de l'API, puis les touches selon l'étape.
func (m produitsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case produitsChargesMsg:
		m.etape = produitsListe
		if msg.err != nil {
			m.message, m.erreur = texteErreur(msg.err), true
			return m, nil
		}
		m.produits = msg.produits
		m.table.SetRows(lignesProduits(msg.produits))
		return m, nil

	case produitsActionMsg:
		if msg.err != nil {
			m.etape = produitsListe
			m.message, m.erreur = texteErreur(msg.err), true
			return m, nil
		}
		m.message, m.erreur = msg.texte, false
		return m, m.charger()

	case tea.KeyPressMsg:
		switch m.etape {
		case produitsListe:
			return m.toucheListe(msg)
		case produitsAttente:
			return m, nil // on ignore les touches pendant un appel
		default:
			if msg.String() == "esc" {
				m.etape = produitsListe
				return m, nil
			}
		}
	}

	if m.etape == produitsListe || m.etape == produitsAttente {
		return m, nil
	}

	form, cmd := m.form.Update(msg)
	m.form = form.(*huh.Form)
	if m.form.State == huh.StateCompleted {
		return m.valider()
	}
	return m, cmd
}

// toucheListe gère les touches quand le tableau est affiché.
func (m produitsModel) toucheListe(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.message = ""
	p, ok := m.selection()

	// Nos touches passent avant le tableau : sinon « e » le ferait défiler.
	switch msg.String() {
	case "esc", "q":
		return m, Back
	case "r":
		m.etape = produitsAttente
		return m, m.charger()
	case "n":
		return m.ouvrir(produitsCreation, model.Product{})
	case "enter", "e":
		if ok {
			return m.ouvrir(produitsModification, p)
		}
	case "d":
		if ok {
			return m.ouvrir(produitsSuppression, p)
		}
	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}
	return m, nil
}

// ouvrir affiche le formulaire de l'étape e, pour le produit p.
func (m produitsModel) ouvrir(e etapeProduits, p model.Product) (tea.Model, tea.Cmd) {
	m.etape, m.cible = e, p
	switch e {
	case produitsCreation:
		m.form = huh.NewForm(huh.NewGroup(
			champTexte("name", "Nom", "", true),
			champTexte("description", "Description", "", false),
			champTexte("category", "Catégorie", "", true),
			champPrixHT(""),
			champTVA(2000),
			champActif(true),
		))
	case produitsModification:
		m.form = huh.NewForm(huh.NewGroup(
			champTexte("name", "Nom", p.Name, true),
			champTexte("description", "Description", p.Description, false),
			champTexte("category", "Catégorie", p.Category, true),
			champPrixHT(formatCentimes(p.PriceHT)),
			champTVA(p.TVABP),
			champActif(p.Active),
		))
	case produitsSuppression:
		m.form = huh.NewForm(huh.NewGroup(
			huh.NewConfirm().Key("ok").Title("Supprimer " + p.ID + " ?").
				Description("Suppression définitive s'il n'est référencé ni par un panier ni par une commande.\nSinon il sera désindexé et conservé pour l'historique.").
				Affirmative("Supprimer").Negative("Annuler"),
		))
	}
	m.form = m.form.WithWidth(50)
	return m, m.form.Init()
}

// valider envoie à l'API le formulaire qui vient d'être rempli.
func (m produitsModel) valider() (tea.Model, tea.Cmd) {
	api, p, etape := m.api, m.cible, m.etape

	if etape == produitsSuppression {
		m.etape = produitsListe
		if !m.form.GetBool("ok") { // « Annuler »
			return m, nil
		}
		m.etape = produitsAttente
		return m, m.action(func() (string, error) {
			archived, err := api.DeleteProduct(p.ID)
			if err != nil {
				return "", err
			}
			if archived {
				return "Produit " + p.ID + " désindexé (référencé par un panier ou une commande).", nil
			}
			return "Produit " + p.ID + " supprimé.", nil
		})
	}

	prix, err := parseEuros(m.form.GetString("price_ht"))
	if err != nil {
		m.etape = produitsListe
		m.message, m.erreur = err.Error(), true
		return m, nil
	}
	produit := model.Product{
		ID:          p.ID, // "" en création : c'est l'API qui générera la référence PDT-
		Name:        m.form.GetString("name"),
		Description: m.form.GetString("description"),
		Category:    m.form.GetString("category"),
		PriceHT:     prix,
		TVABP:       tvaDuFormulaire(m.form),
		Active:      m.form.GetBool("active"),
	}
	m.etape = produitsAttente

	if etape == produitsCreation {
		return m, m.action(func() (string, error) {
			cree, err := api.CreateProduct(produit)
			if err != nil {
				return "", err
			}
			return "Produit " + cree.ID + " créé.", nil
		})
	}
	return m, m.action(func() (string, error) {
		if _, err := api.UpdateProduct(produit); err != nil {
			return "", err
		}
		return "Produit " + produit.ID + " modifié.", nil
	})
}

// tvaDuFormulaire lit le taux choisi. Le formulaire garde un int64 ; on
// retombe sur 20 % si la valeur n'a pas le type attendu.
func tvaDuFormulaire(form *huh.Form) int64 {
	if bp, ok := form.Get("tva_bp").(int64); ok {
		return bp
	}
	return 2000
}

// View affiche le tableau ou le formulaire ouvert.
func (m produitsModel) View() tea.View {
	s := styleTitre.Render("Gestion des produits") + "\n"
	aide := "↑/↓ choisir • Entrée modifier • n nouveau\nd supprimer • r recharger • Échap menu"
	switch m.etape {
	case produitsListe:
		s += m.table.View() + "\n"
	case produitsAttente:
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

// selection renvoie le produit sous le curseur ; ok vaut false si la liste est vide.
func (m produitsModel) selection() (p model.Product, ok bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.produits) {
		return model.Product{}, false
	}
	return m.produits[i], true
}

// lignesProduits transforme les produits en lignes de tableau (des chaînes).
func lignesProduits(produits []model.Product) []table.Row {
	rows := make([]table.Row, 0, len(produits))
	for _, p := range produits {
		etat := "actif"
		if !p.Active {
			etat = "désindexé"
		}
		rows = append(rows, table.Row{
			p.ID, p.Name, p.Category, etat,
			formatEuros(p.PriceHT), formatTVA(p.TVABP), formatEuros(p.PriceTTC()),
		})
	}
	return rows
}

// champTexte crée un champ texte prérempli avec valeur. Si requis vaut true,
// le champ refuse une saisie vide.
func champTexte(cle, titre, valeur string, requis bool) *huh.Input {
	champ := huh.NewInput().Key(cle).Title(titre).Value(&valeur)
	if requis {
		champ = champ.Validate(obligatoire)
	}
	return champ
}

// champPrixHT crée le champ du prix HT, en euros. La validation refuse tout ce
// que parseEuros ne sait pas lire.
func champPrixHT(valeur string) *huh.Input {
	return huh.NewInput().Key("price_ht").Title("Prix HT (€)").Placeholder("59,99").Value(&valeur).
		Validate(func(s string) error {
			_, err := parseEuros(s)
			return err
		})
}

// champTVA crée le choix du taux de TVA, présélectionné sur valeur (points de
// base). Un taux inhabituel reste proposé : sinon le formulaire l'écraserait
// sans le dire.
func champTVA(valeur int64) *huh.Select[int64] {
	options := []huh.Option[int64]{
		huh.NewOption("20 %", int64(2000)),
		huh.NewOption("10 %", int64(1000)),
		huh.NewOption("5,5 %", int64(550)),
	}
	switch valeur {
	case 2000, 1000, 550:
	default:
		options = append([]huh.Option[int64]{
			huh.NewOption(formatTVA(valeur)+" (actuel)", valeur),
		}, options...)
	}
	return huh.NewSelect[int64]().Key("tva_bp").Title("TVA").Options(options...).Value(&valeur)
}

// champActif crée la case « Visible dans le catalogue ? », cochée si valeur vaut true.
func champActif(valeur bool) *huh.Confirm {
	return huh.NewConfirm().Key("active").Title("Visible dans le catalogue ?").
		Affirmative("Oui").Negative("Non").Value(&valeur)
}

// parseEuros convertit « 59,99 » ou « 59.99 » en 5999 centimes, sans float64.
func parseEuros(s string) (int64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, errors.New("le prix est requis")
	}
	if strings.Count(s, ".") > 1 {
		return 0, errors.New("prix invalide")
	}

	parties := strings.SplitN(s, ".", 2)
	euros, err := strconv.ParseInt(parties[0], 10, 64)
	if err != nil || euros < 0 {
		return 0, errors.New("prix invalide")
	}
	if euros > (1<<63-1-99)/100 { // euros*100 + centimes doit tenir dans un int64
		return 0, errors.New("prix trop élevé")
	}

	var centimes int64
	if len(parties) == 2 {
		frac := parties[1]
		if len(frac) == 0 || len(frac) > 2 {
			return 0, errors.New("prix invalide")
		}
		if len(frac) == 1 {
			frac += "0" // « 1,2 » vaut 1,20
		}
		centimes, err = strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, errors.New("prix invalide")
		}
	}
	return euros*100 + centimes, nil
}

// formatCentimes renvoie « 59,99 » sans symbole, pour préremplir le formulaire.
func formatCentimes(cents int64) string {
	return fmt.Sprintf("%d,%02d", cents/100, cents%100)
}

// formatEuros renvoie « 59,99 € » pour l'affichage.
func formatEuros(cents int64) string {
	return formatCentimes(cents) + " €"
}

// formatTVA renvoie « 20,00 % » à partir de points de base.
func formatTVA(bp int64) string {
	return fmt.Sprintf("%d,%02d %%", bp/100, bp%100)
}
