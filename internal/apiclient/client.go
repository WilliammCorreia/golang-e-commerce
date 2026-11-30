package apiclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client parle à l'API et garde le jeton de session.
// Ses champs sont privés : on passe par ses méthodes.
type Client struct {
	baseURL    string       // adresse de l'API, sans "/" à la fin
	token      string       // vide tant qu'on n'est pas connecté
	httpClient *http.Client // client HTTP de la bibliothèque standard
}

// New crée un Client pour l'API située à baseURL.
// Toujours passer par New : un Client vide aurait un httpClient nil.
func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"), // évite "...8080//orders"
		httpClient: &http.Client{
			Timeout: 10 * time.Second, // on n'attend pas l'API indéfiniment
		},
	}
}

// SetToken garde le jeton reçu à la connexion.
// Récepteur pointeur : on modifie le vrai Client, pas une copie.
func (c *Client) SetToken(token string) {
	c.token = token
}

// IsAuthenticated indique si on a un jeton de session.
func (c *Client) IsAuthenticated() bool {
	return c.token != ""
}

// do envoie une requête et renvoie la réponse brute.
// body est envoyé en JSON s'il n'est pas nil. L'appelant ferme resp.Body.
func (c *Client) do(method, path string, body any) (*http.Response, error) {
	var reader io.Reader // nil par défaut : pas de corps, comme pour un GET
	if body != nil {
		jsonBody, err := json.Marshal(body) // struct Go vers JSON
		if err != nil {
			return nil, fmt.Errorf("encodage JSON : %w", err)
		}
		reader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, c.baseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("création de la requête : %w", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.IsAuthenticated() {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req) // échoue si le serveur est éteint
	if err != nil {
		return nil, fmt.Errorf("envoi de la requête : %w", err)
	}
	return resp, nil
}

// APIError est une réponse d'erreur de l'API (code hors 2xx).
// Les écrans la récupèrent avec errors.As, par exemple pour gérer un 401.
type APIError struct {
	StatusCode int    // rempli depuis la réponse HTTP, pas depuis le JSON
	Message    string `json:"error"` // l'API répond {"error": "..."}
}

// Error permet à APIError de satisfaire l'interface error.
func (e *APIError) Error() string {
	return fmt.Sprintf("erreur %d : %s", e.StatusCode, e.Message)
}

// call envoie la requête puis lit la réponse : en cas de succès, le JSON remplit out
// (nil s'il n'y a rien à lire) ; sinon on renvoie une *APIError.
func (c *Client) call(method, path string, body, out any) error {
	resp, err := c.do(method, path, body)
	if err != nil {
		return err // resp vaut nil ici, on n'y touche pas
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out != nil {
			if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
				return fmt.Errorf("décodage de la réponse : %w", err)
			}
		}
		return nil
	}

	// Le corps n'est pas toujours du JSON (le 404 du ServeMux est du texte),
	// donc on ignore l'échec du décodage : le code HTTP suffit.
	var apiErr APIError
	_ = json.NewDecoder(resp.Body).Decode(&apiErr)
	apiErr.StatusCode = resp.StatusCode
	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(resp.StatusCode) // "Not Found", "Unauthorized"...
	}
	return &apiErr
}
