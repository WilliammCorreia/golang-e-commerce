package model

// PriceTTC calcule le prix TTC en centimes. tvaBP est le taux en points de base
// (2000 = 20 %) et le + 5000 arrondit au centime le plus proche.
func PriceTTC(priceHT, tvaBP int64) int64 {
	return (priceHT*(10000+tvaBP) + 5000) / 10000
}
