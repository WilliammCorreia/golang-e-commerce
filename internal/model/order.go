package model

import "time"

// OrderStatus est le statut d'une commande. Sa valeur est en anglais (base de
// données et JSON) ; Label donne le texte français à afficher.
type OrderStatus string

// Les cinq statuts possibles d'une commande.
const (
	StatusPending   OrderStatus = "pending"   // en attente (commande créée par un admin)
	StatusPaid      OrderStatus = "paid"      // payée (après un paiement réussi)
	StatusShipping  OrderStatus = "shipping"  // en cours de livraison
	StatusDelivered OrderStatus = "delivered" // livrée
	StatusCancelled OrderStatus = "cancelled" // annulée, avec une raison obligatoire
)

// Label renvoie le statut en français, pour l'affichage à l'écran.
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

// Valid indique si s est l'un des cinq statuts connus. L'API l'utilise pour
// refuser un statut inventé envoyé par un client.
func (s OrderStatus) Valid() bool {
	switch s {
	case StatusPending, StatusPaid, StatusShipping, StatusDelivered, StatusCancelled:
		return true
	}
	return false
}

// OrderItem est une ligne de commande. Le prix est figé au moment de l'achat :
// si le produit change de prix ensuite, la commande garde l'ancien.
type OrderItem struct {
	ProductID    string `json:"product_id"`     // identifiant métier, ex. PDT-7D2K8N
	Name         string `json:"name"`           // nom du produit au moment de l'achat
	UnitPriceTTC int64  `json:"unit_price_ttc"` // prix unitaire TTC, en centimes
	Quantity     int    `json:"quantity"`
}

// Order est une commande : ses lignes, sa date, son statut et son identifiant
// métier (ex. CMD-1F2S8B).
type Order struct {
	ID           string      `json:"id"`                      // identifiant métier CMD-XXXXXX
	UserEmail    string      `json:"user_email"`              // le client, pour l'affichage admin
	Status       OrderStatus `json:"status"`                  // valeur anglaise, ex. "paid"
	CancelReason string      `json:"cancel_reason,omitempty"` // seulement si annulée
	CardLast4    string      `json:"card_last4,omitempty"`    // 4 derniers chiffres, jamais plus
	Items        []OrderItem `json:"items"`
	CreatedAt    time.Time   `json:"created_at"`
}

// Total renvoie le montant TTC de la commande, en centimes : la somme des
// prix unitaires multipliés par les quantités.
func (o Order) Total() int64 {
	var total int64 // zero value : 0
	for _, item := range o.Items {
		total += item.UnitPriceTTC * int64(item.Quantity) // conversion explicite (module 2)
	}
	return total
}
