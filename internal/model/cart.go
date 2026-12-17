package model

// CartItem est une ligne du panier : un produit et la quantité voulue.
// UnitPriceTTC est le prix TTC unitaire au moment où le panier est lu.
type CartItem struct {
	ProductID    string `json:"product_id"`     // ex. PDT-7D2K8N
	Name         string `json:"name"`           // nom du produit
	UnitPriceTTC int64  `json:"unit_price_ttc"` // prix TTC unitaire en centimes
	Quantity     int    `json:"quantity"`
	Available    bool   `json:"available"` // false = produit désindexé depuis (active = 0)
}

// Total renvoie le prix TTC de la ligne en centimes.
func (it CartItem) Total() int64 {
	return it.UnitPriceTTC * int64(it.Quantity)
}

// Cart est le panier d'un client : sa référence BSK- et ses lignes.
// La livraison est toujours gratuite : le total est la somme des lignes.
type Cart struct {
	ID    string     `json:"id"` // référence métier, ex. BSK-1KH8E7
	Items []CartItem `json:"items"`
}

// Total renvoie le montant TTC du panier en centimes.
func (c Cart) Total() int64 {
	var total int64
	for _, it := range c.Items {
		total += it.Total()
	}
	return total
}

// CartItemRequest est le corps envoyé pour ajouter un produit au panier.
type CartItemRequest struct {
	ProductID string `json:"product_id"` // ex. PDT-7D2K8N
	Quantity  int    `json:"quantity"`
}

// CartQuantityRequest est le corps envoyé pour modifier la quantité d'une
// ligne du panier. La quantité vaut au moins 1 : pour retirer un produit, on
// appelle DELETE /cart/items/{id}.
type CartQuantityRequest struct {
	Quantity int `json:"quantity"`
}
