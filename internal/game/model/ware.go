package model

// Ware is the open identifier used by the economy. The constants are the
// built-in ware vocabulary understood by the game domain.
type Ware = string

const (
	WareIronOre      Ware = "IronOre"
	WareGold         Ware = "Gold"
	WareWool         Ware = "Wool"
	WareSugarCane    Ware = "SugarCane"
	WareTobacco      Ware = "Tobacco"
	WareMeat         Ware = "Meat"
	WareGrain        Ware = "Grain"
	WareFlour        Ware = "Flour"
	WareIron         Ware = "Iron"
	WareSwords       Ware = "Swords"
	WareMusket       Ware = "Musket"
	WareCannons      Ware = "Cannons"
	WareFood         Ware = "Food"
	WareTobaccoGoods Ware = "TobaccoGoods"
	WareSpices       Ware = "Spices"
	WareCocoa        Ware = "Cocoa"
	WareAlcohol      Ware = "Alcohol"
	WareCloth        Ware = "Cloth"
	WareClothing     Ware = "Clothing"
	WareJewelry      Ware = "Jewelry"
	WareTool         Ware = "Tool"
	WareWood         Ware = "Wood"
	WareStones       Ware = "Stones"

	// Bootstrap aliases retained for existing game setup code.
	Tools Ware = WareTool
	Wood  Ware = WareWood
	Food  Ware = WareFood
)
