package model

import "time"

// OrderStatus est le statut d'une commande, en anglais dans la base et le JSON.
// Label donne le texte français à afficher.
type OrderStatus string

// Les cinq statuts possibles d'une commande.
const (
	StatusPending   OrderStatus = "pending"   // en attente (créée par un admin)
	StatusPaid      OrderStatus = "paid"      // payée
	StatusShipping  OrderStatus = "shipping"  // en cours de livraison
	StatusDelivered OrderStatus = "delivered" // livrée
	StatusCancelled OrderStatus = "cancelled" // annulée, avec une raison
)

// Label renvoie le statut en français, pour l'écran.
func (s OrderStatus) Label() string {
	switch s {
	case StatusPending:
		return "en attente"
	case StatusPaid:
		return "payée"
	case StatusShipping:
		return "en cours de livraison"
	case StatusDelivered:
		return "livrée"
	case StatusCancelled:
		return "annulée"
	default:
		return string(s) // statut inconnu : on l'affiche tel quel
	}
}

// Valid indique si s fait partie des cinq statuts.
// L'API s'en sert pour refuser un statut inventé.
func (s OrderStatus) Valid() bool {
	switch s {
	case StatusPending, StatusPaid, StatusShipping, StatusDelivered, StatusCancelled:
		return true
	}
	return false
}

// OrderItem est une ligne de commande. Son prix est figé à l'achat :
// si le produit change de prix ensuite, la commande garde l'ancien.
type OrderItem struct {
	ProductID    string `json:"product_id"`     // ex. PDT-7D2K8N
	Name         string `json:"name"`           // nom du produit
	UnitPriceTTC int64  `json:"unit_price_ttc"` // en centimes
	Quantity     int    `json:"quantity"`
}

// Order est une commande avec ses lignes, sa date et son statut.
type Order struct {
	ID           string      `json:"id"`                      // ex. CMD-1F2S8B
	UserEmail    string      `json:"user_email"`              // le client, affiché côté admin
	Status       OrderStatus `json:"status"`                  // ex. "paid"
	CancelReason string      `json:"cancel_reason,omitempty"` // seulement si annulée
	CardLast4    string      `json:"card_last4,omitempty"`    // les 4 derniers chiffres, rien de plus
	Items        []OrderItem `json:"items"`
	CreatedAt    time.Time   `json:"created_at"`
}

// Total renvoie le montant TTC en centimes : la somme des prix fois les quantités.
func (o Order) Total() int64 {
	var total int64
	for _, item := range o.Items {
		total += item.UnitPriceTTC * int64(item.Quantity) // Go veut la conversion explicite
	}
	return total
}

// StatusUpdate est le corps envoyé par l'admin pour changer le statut d'une commande.
type StatusUpdate struct {
	Status OrderStatus `json:"status"`
	Reason string      `json:"reason,omitempty"` // obligatoire pour annuler
}

// AdminOrderRequest est le corps envoyé par l'admin pour créer une commande à un client.
type AdminOrderRequest struct {
	UserEmail string            `json:"user_email"`
	Items     []CartItemRequest `json:"items"`
}
