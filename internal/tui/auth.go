package tui

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"e-commerce/internal/apiclient"
)

// errReserveAdmin signale qu'un compte client a tenté d'ouvrir l'application admin.
var errReserveAdmin = errors.New("accès réservé aux administrateurs")

// etapeAuth est le formulaire affiché par l'écran de connexion.
type etapeAuth int

const (
	etapeChoix       etapeAuth = iota // se connecter ou créer un compte (client seulement)
	etapeConnexion                    // email + mot de passe
	etapeInscription                  // email + nouveau mot de passe
	etapeCode                         // code de confirmation reçu par mail
	etapeOubli                        // email du compte dont on a oublié le mot de passe
	etapeReset                        // code reçu par mail + nouveau mot de passe
)

// Résultats des appels à l'API. Une tea.Cmd les renvoie à Update.
type (
	connexionMsg   struct{ err error }
	inscriptionMsg struct{ err error }
	codeMsg        struct{ err error }
	oubliMsg       struct{ err error }
	resetMsg       struct{ err error }
)

// authModel est le premier écran des deux applications. Une fois
// l'utilisateur connecté, il laisse la place à l'application (le menu).
type authModel struct {
	api     *apiclient.Client
	admin   bool             // application admin : seul un administrateur peut entrer
	suite   func() tea.Model // l'application à ouvrir une fois connecté
	etape   etapeAuth
	form    *huh.Form
	email   string // gardé d'un formulaire à l'autre
	message string // résultat de la dernière action
	erreur  bool   // message en rouge (erreur) ou en vert (succès)
	attente bool   // un appel à l'API est en cours
}

// newAuth crée l'écran de connexion. suite construit l'application
// qui s'ouvre après la connexion ; admin la réserve aux administrateurs.
func newAuth(api *apiclient.Client, admin bool, suite func() tea.Model) authModel {
	m := authModel{api: api, admin: admin, suite: suite}
	if admin {
		return m.ouvrir(etapeConnexion) // pas d'inscription dans l'application admin
	}
	return m.ouvrir(etapeChoix)
}

// ouvrir passe à l'étape e, avec un formulaire neuf.
func (m authModel) ouvrir(e etapeAuth) authModel {
	m.etape = e
	switch e {
	case etapeChoix:
		m.form = huh.NewForm(huh.NewGroup(
			huh.NewSelect[etapeAuth]().Key("choix").Title("Que veux-tu faire ?").Options(
				huh.NewOption("Se connecter", etapeConnexion),
				huh.NewOption("Créer un compte", etapeInscription),
				huh.NewOption("Mot de passe oublié", etapeOubli),
			),
		))
	case etapeConnexion:
		m.form = huh.NewForm(huh.NewGroup(champEmail(m.email), champMotDePasse(false)))
	case etapeInscription:
		m.form = huh.NewForm(huh.NewGroup(champEmail(m.email), champMotDePasse(true)))
	case etapeCode:
		m.form = huh.NewForm(huh.NewGroup(
			huh.NewInput().Key("code").Title("Code reçu pour " + m.email).CharLimit(6).Validate(obligatoire),
		))
	case etapeOubli:
		m.form = huh.NewForm(huh.NewGroup(champEmail(m.email)))
	case etapeReset:
		m.form = huh.NewForm(huh.NewGroup(
			huh.NewInput().Key("code").Title("Code reçu pour "+m.email).CharLimit(6).Validate(obligatoire),
			champMotDePasse(true),
		))
	}
	m.form = m.form.WithWidth(50)
	return m
}

// Init démarre le formulaire (curseur, taille de la fenêtre).
func (m authModel) Init() tea.Cmd {
	return m.form.Init()
}

// Update reçoit les touches et les réponses de l'API.
func (m authModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if msg.String() == "esc" && !m.admin && !m.attente && m.etape != etapeChoix {
			m.message = ""
			m = m.ouvrir(etapeChoix)
			return m, m.form.Init()
		}

	case connexionMsg:
		m.attente = false
		if msg.err != nil {
			m = m.ouvrir(etapeConnexion).avecErreur(msg.err)
			return m, m.form.Init()
		}
		// Connecté : l'application remplace cet écran.
		app := m.suite()
		return app, app.Init()

	case inscriptionMsg:
		m.attente = false
		if msg.err != nil {
			m = m.ouvrir(etapeInscription).avecErreur(msg.err)
			return m, m.form.Init()
		}
		m.message, m.erreur = "Compte créé : saisis le code reçu par mail.", false
		m = m.ouvrir(etapeCode)
		return m, m.form.Init()

	case codeMsg:
		m.attente = false
		if msg.err != nil {
			m = m.ouvrir(etapeCode).avecErreur(msg.err)
			return m, m.form.Init()
		}
		m.message, m.erreur = "Compte confirmé : tu peux te connecter.", false
		m = m.ouvrir(etapeConnexion)
		return m, m.form.Init()

	case oubliMsg:
		m.attente = false
		if msg.err != nil {
			m = m.ouvrir(etapeOubli).avecErreur(msg.err)
			return m, m.form.Init()
		}
		m.message, m.erreur = "Si ce compte existe, un code vient de partir par mail.", false
		m = m.ouvrir(etapeReset)
		return m, m.form.Init()

	case resetMsg:
		m.attente = false
		if msg.err != nil {
			m = m.ouvrir(etapeReset).avecErreur(msg.err)
			return m, m.form.Init()
		}
		m.message, m.erreur = "Mot de passe modifié : tu peux te connecter.", false
		m = m.ouvrir(etapeConnexion)
		return m, m.form.Init()
	}

	if m.attente {
		return m, nil // on ignore les touches pendant un appel
	}

	// Le reste va au formulaire huh (voir la section Charm du CLAUDE.md).
	form, cmd := m.form.Update(msg)
	m.form = form.(*huh.Form)
	if m.form.State == huh.StateCompleted {
		return m.valider()
	}
	return m, cmd
}

// valider agit selon le formulaire qui vient d'être rempli.
func (m authModel) valider() (tea.Model, tea.Cmd) {
	api, admin := m.api, m.admin // copiés : la tea.Cmd tourne à part
	m.message = ""

	switch m.etape {
	case etapeChoix:
		m = m.ouvrir(m.form.Get("choix").(etapeAuth))
		return m, m.form.Init()

	case etapeConnexion:
		email, mdp := m.form.GetString("email"), m.form.GetString("password")
		m.email, m.attente = email, true
		return m, func() tea.Msg {
			return connexionMsg{err: connecter(api, email, mdp, admin)}
		}

	case etapeInscription:
		email, mdp := m.form.GetString("email"), m.form.GetString("password")
		m.email, m.attente = email, true
		return m, func() tea.Msg {
			return inscriptionMsg{err: api.Register(email, mdp)}
		}

	case etapeCode:
		email, code := m.email, m.form.GetString("code")
		m.attente = true
		return m, func() tea.Msg {
			return codeMsg{err: api.Confirm(email, code)}
		}

	case etapeOubli:
		email := m.form.GetString("email")
		m.email, m.attente = email, true
		return m, func() tea.Msg {
			return oubliMsg{err: api.ForgotPassword(email)}
		}

	case etapeReset:
		email, code, mdp := m.email, m.form.GetString("code"), m.form.GetString("password")
		m.attente = true
		return m, func() tea.Msg {
			return resetMsg{err: api.ResetPassword(email, code, mdp)}
		}
	}
	return m, nil
}

// avecErreur affiche err en rouge.
func (m authModel) avecErreur(err error) authModel {
	m.message, m.erreur = texteErreur(err), true
	return m
}

// View affiche le titre, le formulaire, le dernier message et l'aide.
func (m authModel) View() tea.View {
	titres := map[etapeAuth]string{
		etapeChoix:       "Bienvenue dans notre boutique ♥",
		etapeConnexion:   "Connexion",
		etapeInscription: "Créer un compte",
		etapeCode:        "Confirmer le compte",
		etapeOubli:       "Mot de passe oublié",
		etapeReset:       "Nouveau mot de passe",
	}
	titre := titres[m.etape]
	if m.admin {
		titre = "Administration : connexion"
	}

	s := styleTitre.Render(titre) + "\n"
	if m.attente {
		s += "Un instant…\n"
	} else {
		s += m.form.View() + "\n"
	}
	s += vueMessage(m.message, m.erreur)

	aide := "ctrl+c quitter"
	if !m.admin && m.etape != etapeChoix {
		aide = "Échap retour • ctrl+c quitter"
	}
	s += "\n" + styleAide.Render(aide)

	v := tea.NewView(styleCadre.Render(s))
	v.AltScreen = true // cet écran est affiché avant l'app, qui règle d'habitude ce point
	return v
}

// connecter ouvre la session. Dans l'application admin, il vérifie aussi le rôle.
func connecter(api *apiclient.Client, email, mdp string, admin bool) error {
	if err := api.Login(email, mdp); err != nil {
		return err
	}
	if !admin {
		return nil
	}
	u, err := api.Me()
	if err != nil {
		return err
	}
	if !u.IsAdmin {
		_ = api.Logout() // on ne garde pas une session inutile
		return errReserveAdmin
	}
	return nil
}

// texteErreur transforme une erreur en phrase pour l'écran.
func texteErreur(err error) string {
	var apiErr *apiclient.APIError
	switch {
	case errors.As(err, &apiErr):
		return apiErr.Message // le message de l'API, par exemple « email déjà utilisé »
	case errors.Is(err, errReserveAdmin):
		return err.Error()
	default:
		return "Serveur injoignable, réessaie plus tard."
	}
}

// vueMessage affiche le message en vert ou en rouge, ou rien s'il est vide.
func vueMessage(message string, erreur bool) string {
	if message == "" {
		return ""
	}
	if erreur {
		return "\n" + styleErreur.Render(message) + "\n"
	}
	return "\n" + styleSucces.Render(message) + "\n"
}

// champEmail crée le champ email, prérempli avec valeur.
func champEmail(valeur string) *huh.Input {
	return huh.NewInput().Key("email").Title("Email").Value(&valeur).
		Validate(func(s string) error {
			if !strings.Contains(s, "@") {
				return errors.New("il manque le @")
			}
			return nil
		})
}

// champMotDePasse crée le champ mot de passe, masqué. Pour un nouveau mot
// de passe, il exige 12 caractères, comme l'API.
func champMotDePasse(nouveau bool) *huh.Input {
	return huh.NewInput().Key("password").Title("Mot de passe").EchoMode(huh.EchoModePassword).
		Validate(func(s string) error {
			if nouveau && len(s) < 12 {
				return errors.New("au moins 12 caractères")
			}
			return obligatoire(s)
		})
}

// obligatoire refuse un champ vide.
func obligatoire(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("champ obligatoire")
	}
	return nil
}
