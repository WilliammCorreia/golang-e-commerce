package tui

import (
	"strconv"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"e-commerce/internal/apiclient"
	"e-commerce/internal/model"
)

// etapeUsers dit ce qu'affiche l'écran des utilisateurs.
type etapeUsers int

const (
	usersListe        etapeUsers = iota // le tableau
	usersCreation                       // formulaire « nouveau compte »
	usersModification                   // formulaire « modifier »
	usersSuppression                    // demande de confirmation
	usersAttente                        // un appel à l'API est en cours
)

// Résultats des appels à l'API.
type (
	usersChargesMsg struct {
		users []model.User
		err   error
	}
	usersActionMsg struct {
		texte string // le message à afficher si tout s'est bien passé
		err   error
	}
)

// usersModel est l'écran admin « Gérer les utilisateurs ».
type usersModel struct {
	api     *apiclient.Client
	table   table.Model
	users   []model.User // dans le même ordre que les lignes du tableau
	etape   etapeUsers
	form    *huh.Form
	cible   model.User // le compte modifié ou supprimé
	message string
	erreur  bool
}

// newUsers crée l'écran. Init lance le chargement de la liste.
func newUsers(api *apiclient.Client) usersModel {
	styles := table.DefaultStyles()
	styles.Selected = styleSelection

	t := table.New(
		table.WithColumns([]table.Column{
			{Title: "ID", Width: 4},
			{Title: "Email", Width: 30},
			{Title: "Rôle", Width: 8},
			{Title: "Confirmé", Width: 9},
		}),
		table.WithFocused(true),
		table.WithWidth(60), // obligatoire en v2 : sans largeur, les lignes ne s'affichent pas
		table.WithHeight(10),
		table.WithStyles(styles),
	)
	return usersModel{api: api, table: t, etape: usersAttente}
}

// Init charge la liste dès l'ouverture de l'écran.
func (m usersModel) Init() tea.Cmd {
	return m.charger()
}

// charger renvoie la commande qui lit la liste des comptes.
func (m usersModel) charger() tea.Cmd {
	api := m.api
	return func() tea.Msg {
		users, err := api.ListUsers()
		return usersChargesMsg{users: users, err: err}
	}
}

// action lance appel en arrière-plan, puis renvoie texte s'il réussit.
func (m usersModel) action(texte string, appel func() error) tea.Cmd {
	return func() tea.Msg {
		return usersActionMsg{texte: texte, err: appel()}
	}
}

// Update gère les réponses de l'API, puis les touches selon l'étape.
func (m usersModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case usersChargesMsg:
		m.etape = usersListe
		if msg.err != nil {
			m.message, m.erreur = texteErreur(msg.err), true
			return m, nil
		}
		m.users = msg.users
		m.table.SetRows(lignes(msg.users))
		return m, nil

	case usersActionMsg:
		if msg.err != nil {
			m.etape = usersListe
			m.message, m.erreur = texteErreur(msg.err), true
			return m, nil
		}
		m.message, m.erreur = msg.texte, false
		return m, m.charger() // la liste a changé : on la relit

	case tea.KeyPressMsg:
		switch m.etape {
		case usersListe:
			return m.toucheListe(msg)
		case usersAttente:
			return m, nil // on ignore les touches pendant un appel
		default:
			if msg.String() == "esc" { // un formulaire est ouvert : on l'abandonne
				m.etape = usersListe
				return m, nil
			}
		}
	}

	if m.etape == usersListe || m.etape == usersAttente {
		return m, nil
	}

	// Un formulaire est ouvert : même méthode que dans auth.go.
	form, cmd := m.form.Update(msg)
	m.form = form.(*huh.Form)
	if m.form.State == huh.StateCompleted {
		return m.valider()
	}
	return m, cmd
}

// toucheListe gère les touches quand le tableau est affiché.
func (m usersModel) toucheListe(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	m.message = ""
	u, ok := m.selection()

	// Nos touches passent avant le tableau : sinon « d » le ferait défiler.
	switch msg.String() {
	case "esc", "q":
		return m, Back
	case "r":
		m.etape = usersAttente
		return m, m.charger()
	case "n":
		return m.ouvrir(usersCreation, model.User{})
	case "enter", "e":
		if ok {
			return m.ouvrir(usersModification, u)
		}
	case "d":
		if ok {
			return m.ouvrir(usersSuppression, u)
		}
	case "c":
		if ok && u.Confirmed {
			m.message, m.erreur = u.Email+" est déjà confirmé.", false
		} else if ok {
			m.etape = usersAttente
			api := m.api
			return m, m.action(u.Email+" confirmé.", func() error { return api.ConfirmUser(u.ID) })
		}
	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg) // flèches, pages…
		return m, cmd
	}
	return m, nil
}

// ouvrir affiche le formulaire de l'étape e, pour le compte u.
func (m usersModel) ouvrir(e etapeUsers, u model.User) (tea.Model, tea.Cmd) {
	m.etape, m.cible = e, u
	switch e {
	case usersCreation:
		m.form = huh.NewForm(huh.NewGroup(
			champEmail(""),
			champMotDePasse(true),
			champAdmin(false),
		))
	case usersModification:
		m.form = huh.NewForm(huh.NewGroup(
			champEmail(u.Email),
			champAdmin(u.IsAdmin),
		))
	case usersSuppression:
		m.form = huh.NewForm(huh.NewGroup(
			huh.NewConfirm().Key("ok").Title("Supprimer " + u.Email + " ?").
				Description("Cette action est définitive.").
				Affirmative("Supprimer").Negative("Annuler"),
		))
	}
	m.form = m.form.WithWidth(50)
	return m, m.form.Init()
}

// valider envoie à l'API le formulaire qui vient d'être rempli.
func (m usersModel) valider() (tea.Model, tea.Cmd) {
	api, u, etape := m.api, m.cible, m.etape
	m.etape = usersAttente // les touches sont ignorées jusqu'à la réponse

	switch etape {
	case usersCreation:
		email, mdp, admin := m.form.GetString("email"), m.form.GetString("password"), m.form.GetBool("admin")
		return m, m.action("Compte "+email+" créé.", func() error {
			_, err := api.CreateUser(email, mdp, admin)
			return err
		})

	case usersModification:
		req, change := changements(u, m.form.GetString("email"), m.form.GetBool("admin"))
		if !change {
			m.etape = usersListe
			m.message, m.erreur = "Aucun changement.", false
			return m, nil
		}
		return m, m.action("Compte modifié.", func() error {
			_, err := api.UpdateUser(u.ID, req)
			return err
		})

	case usersSuppression:
		if !m.form.GetBool("ok") { // « Annuler »
			m.etape = usersListe
			return m, nil
		}
		return m, m.action("Compte "+u.Email+" supprimé.", func() error {
			return api.DeleteUser(u.ID)
		})
	}
	return m, nil
}

// View affiche le tableau ou le formulaire ouvert.
func (m usersModel) View() tea.View {
	s := styleTitre.Render("Gestion des utilisateurs") + "\n"
	aide := "↑/↓ choisir • Entrée modifier • n nouveau\nc confirmer • d supprimer • r recharger • Échap menu"
	switch m.etape {
	case usersListe:
		s += m.table.View() + "\n"
	case usersAttente:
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

// selection renvoie le compte sous le curseur ; ok vaut false si la liste est vide.
func (m usersModel) selection() (u model.User, ok bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.users) {
		return model.User{}, false
	}
	return m.users[i], true
}

// changements ne remplit que les champs modifiés. Les autres restent nil,
// donc absents du JSON (omitempty) : l'API ne les touche pas.
func changements(avant model.User, email string, admin bool) (model.UpdateUserRequest, bool) {
	var req model.UpdateUserRequest
	if email != avant.Email {
		req.Email = &email
	}
	if admin != avant.IsAdmin {
		req.IsAdmin = &admin
	}
	return req, req.Email != nil || req.IsAdmin != nil
}

// lignes transforme les comptes en lignes de tableau (des chaînes).
func lignes(users []model.User) []table.Row {
	rows := make([]table.Row, 0, len(users))
	for _, u := range users {
		role, confirme := "client", "non"
		if u.IsAdmin {
			role = "admin"
		}
		if u.Confirmed {
			confirme = "oui"
		}
		rows = append(rows, table.Row{strconv.FormatInt(u.ID, 10), u.Email, role, confirme})
	}
	return rows
}

// champAdmin crée la case « Administrateur ? », cochée si valeur vaut true.
func champAdmin(valeur bool) *huh.Confirm {
	return huh.NewConfirm().Key("admin").Title("Administrateur ?").
		Affirmative("Oui").Negative("Non").Value(&valeur)
}
