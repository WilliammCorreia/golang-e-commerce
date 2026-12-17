package tui

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"e-commerce/internal/apiclient"
	"e-commerce/internal/model"
)

// etapeRecherche dit ce qu'affiche l'écran de recherche.
type etapeRecherche int

const (
	rechercheFormulaire etapeRecherche = iota // les critères à saisir
	rechercheResultats                        // le tableau des produits trouvés
	rechercheAttente                          // un appel à l'API est en cours
)

// rechercheMsg porte le résultat de l'appel à l'API.
type rechercheMsg struct {
	produits []model.Product
	err      error
}

// rechercheModel est l'écran client « Rechercher un produit ».
type rechercheModel struct {
	api      *apiclient.Client
	form     *huh.Form
	table    table.Model
	produits []model.Product // dans le même ordre que les lignes du tableau
	etape    etapeRecherche
	message  string
	erreur   bool
}

// newRecherche crée l'écran, qui s'ouvre sur le formulaire des critères.
func newRecherche(api *apiclient.Client) rechercheModel {
	styles := table.DefaultStyles()
	styles.Selected = styleSelection

	t := table.New(
		table.WithColumns([]table.Column{
			{Title: "Réf.", Width: 11},
			{Title: "Nom", Width: 26},
			{Title: "Catégorie", Width: 12},
			{Title: "Prix HT", Width: 10},
			{Title: "TVA", Width: 8},
			{Title: "Prix TTC", Width: 10},
		}),
		table.WithFocused(true),
		table.WithWidth(77), // obligatoire en v2 : sans largeur, les lignes ne s'affichent pas
		table.WithHeight(10),
		table.WithStyles(styles),
	)
	return rechercheModel{api: api, form: formulaireRecherche(), table: t, etape: rechercheFormulaire}
}

// Init démarre le formulaire (curseur, taille de la fenêtre).
func (m rechercheModel) Init() tea.Cmd {
	return m.form.Init()
}

// Update gère le formulaire, la réponse de l'API et les touches des résultats.
func (m rechercheModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case rechercheMsg:
		if msg.err != nil { // on revient au formulaire avec l'erreur affichée
			m.etape, m.form = rechercheFormulaire, formulaireRecherche()
			m.message, m.erreur = texteErreur(msg.err), true
			return m, m.form.Init()
		}
		m.etape = rechercheResultats
		m.message, m.erreur = "", false
		m.produits = msg.produits
		m.table.SetRows(lignesCatalogue(msg.produits))
		return m, nil

	case tea.KeyPressMsg:
		switch m.etape {
		case rechercheAttente:
			return m, nil // on ignore les touches pendant l'appel
		case rechercheResultats:
			return m.toucheResultats(msg)
		default:
			if msg.String() == "esc" { // on quitte la recherche
				return m, Back
			}
		}
	}

	if m.etape != rechercheFormulaire {
		return m, nil
	}

	// Le formulaire est ouvert : même méthode que dans users.go.
	form, cmd := m.form.Update(msg)
	m.form = form.(*huh.Form)
	if m.form.State == huh.StateCompleted {
		return m.lancer()
	}
	return m, cmd
}

// toucheResultats gère les touches quand le tableau des résultats est affiché.
func (m rechercheModel) toucheResultats(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		return m, Back
	case "r", "n": // nouvelle recherche : formulaire vierge
		m.etape, m.form = rechercheFormulaire, formulaireRecherche()
		m.message = ""
		return m, m.form.Init()
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg) // flèches, pages…
	return m, cmd
}

// lancer construit le filtre avec les critères saisis, puis interroge l'API en
// arrière-plan.
func (m rechercheModel) lancer() (tea.Model, tea.Cmd) {
	filtre, msg := filtreDuFormulaire(m.form)
	if msg != "" { // fourchette à l'envers, par exemple
		m.form = formulaireRecherche()
		m.message, m.erreur = msg, true
		return m, m.form.Init()
	}

	api := m.api
	m.etape, m.message = rechercheAttente, ""
	return m, func() tea.Msg {
		produits, err := api.SearchProducts(filtre)
		return rechercheMsg{produits: produits, err: err}
	}
}

// View affiche le formulaire, l'attente ou les résultats.
func (m rechercheModel) View() tea.View {
	s := styleTitre.Render("Rechercher un produit") + "\n"
	aide := "Entrée lancer la recherche • Échap menu"
	switch m.etape {
	case rechercheAttente:
		s += "Recherche en cours…\n"
		aide = ""
	case rechercheResultats:
		if len(m.produits) == 0 {
			s += "Aucun produit ne correspond à ces critères.\n"
		} else {
			s += strconv.Itoa(len(m.produits)) + " produit(s) trouvé(s) :\n" + m.table.View() + "\n"
		}
		aide = "↑/↓ choisir • r nouvelle recherche • Échap menu"
	default:
		s += m.form.View() + "\n"
	}
	s += vueMessage(m.message, m.erreur)
	if aide != "" {
		s += "\n" + styleAide.Render(aide)
	}
	return tea.NewView(styleCadre.Render(s))
}

// formulaireRecherche crée le formulaire des critères. Tous sont facultatifs :
// un champ vide ne filtre pas.
func formulaireRecherche() *huh.Form {
	form := huh.NewForm(huh.NewGroup(
		champTexte("name", "Nom contient", "", false),
		champTexte("description", "Description contient", "", false),
		champTexte("category", "Catégorie (exacte)", "", false),
		champPrixOptionnel("price_ht_min", "Prix HT minimum (€)"),
		champPrixOptionnel("price_ht_max", "Prix HT maximum (€)"),
		champPrixOptionnel("price_ttc_min", "Prix TTC minimum (€)"),
		champPrixOptionnel("price_ttc_max", "Prix TTC maximum (€)"),
	))
	return form.WithWidth(50)
}

// champPrixOptionnel crée un champ de prix en euros, facultatif : laissé vide,
// il ne filtre pas ; sinon la validation refuse ce que parseEuros ne sait pas lire.
func champPrixOptionnel(cle, titre string) *huh.Input {
	valeur := ""
	return huh.NewInput().Key(cle).Title(titre).Placeholder("59,99").Value(&valeur).
		Validate(func(s string) error {
			_, err := parsePrixOptionnel(s)
			return err
		})
}

// parsePrixOptionnel convertit un prix saisi en euros (« 59,99 ») en centimes.
// Un champ vide renvoie nil : pas de borne. C'est parseEuros (admin_products.go)
// avec le vide en plus.
func parsePrixOptionnel(s string) (*int64, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	centimes, err := parseEuros(s)
	if err != nil {
		return nil, err
	}
	return &centimes, nil
}

// filtreDuFormulaire construit le filtre à partir des champs saisis. Elle
// renvoie un message d'erreur si une fourchette est à l'envers, sinon "".
func filtreDuFormulaire(form *huh.Form) (model.ProductFilter, string) {
	filtre := model.ProductFilter{
		Name:        strings.TrimSpace(form.GetString("name")),
		Description: strings.TrimSpace(form.GetString("description")),
		Category:    strings.TrimSpace(form.GetString("category")),
	}

	bornes := []struct {
		cle   string
		nom   string
		champ **int64
	}{
		{"price_ht_min", "le prix HT minimum", &filtre.MinPriceHT},
		{"price_ht_max", "le prix HT maximum", &filtre.MaxPriceHT},
		{"price_ttc_min", "le prix TTC minimum", &filtre.MinPriceTTC},
		{"price_ttc_max", "le prix TTC maximum", &filtre.MaxPriceTTC},
	}
	for _, b := range bornes {
		prix, err := parsePrixOptionnel(form.GetString(b.cle))
		if err != nil {
			return model.ProductFilter{}, b.nom + " : " + err.Error()
		}
		*b.champ = prix
	}

	if filtre.MinPriceHT != nil && filtre.MaxPriceHT != nil && *filtre.MinPriceHT > *filtre.MaxPriceHT {
		return model.ProductFilter{}, "le prix HT minimum dépasse le prix maximum"
	}
	if filtre.MinPriceTTC != nil && filtre.MaxPriceTTC != nil && *filtre.MinPriceTTC > *filtre.MaxPriceTTC {
		return model.ProductFilter{}, "le prix TTC minimum dépasse le prix maximum"
	}
	return filtre, ""
}

// lignesCatalogue transforme les produits trouvés en lignes de tableau (des chaînes).
func lignesCatalogue(produits []model.Product) []table.Row {
	rows := make([]table.Row, 0, len(produits))
	for _, p := range produits {
		rows = append(rows, table.Row{
			p.ID, p.Name, p.Category,
			formatEuros(p.PriceHT), formatTVA(p.TVABP), formatEuros(p.PriceTTC()),
		})
	}
	return rows
}
