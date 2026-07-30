package anno1602

import core "github.com/siredmar/mdcii-engine/internal/game/model"

const (
	wareCodeIronOre      uint16 = 0x0961
	wareCodeGold         uint16 = 0x0965
	wareCodeWool         uint16 = 0x05e1
	wareCodeSugarCane    uint16 = 0x05e7
	wareCodeTobacco      uint16 = 0x05e3
	wareCodeMeat         uint16 = 0x05e9
	wareCodeGrain        uint16 = 0x05df
	wareCodeFlour        uint16 = 0x01f5
	wareCodeIron         uint16 = 0x0209
	wareCodeSwords       uint16 = 0x0205
	wareCodeMusket       uint16 = 0x0211
	wareCodeCannons      uint16 = 0x020f
	wareCodeFood         uint16 = 0x0433
	wareCodeTobaccoGoods uint16 = 0x020d
	wareCodeSpices       uint16 = 0x05dd
	wareCodeCocoa        uint16 = 0x05e5
	wareCodeAlcohol      uint16 = 0x0207
	wareCodeCloth        uint16 = 0x01fb
	wareCodeClothing     uint16 = 0x01f9
	wareCodeJewelry      uint16 = 0x0215
	wareCodeTool         uint16 = 0x0203
	wareCodeWood         uint16 = 0x07d1
	wareCodeStones       uint16 = 0x0201
)

var wareByCode = map[uint16]core.Ware{
	wareCodeIronOre:      core.WareIronOre,
	wareCodeGold:         core.WareGold,
	wareCodeWool:         core.WareWool,
	wareCodeSugarCane:    core.WareSugarCane,
	wareCodeTobacco:      core.WareTobacco,
	wareCodeMeat:         core.WareMeat,
	wareCodeGrain:        core.WareGrain,
	wareCodeFlour:        core.WareFlour,
	wareCodeIron:         core.WareIron,
	wareCodeSwords:       core.WareSwords,
	wareCodeMusket:       core.WareMusket,
	wareCodeCannons:      core.WareCannons,
	wareCodeFood:         core.WareFood,
	wareCodeTobaccoGoods: core.WareTobaccoGoods,
	wareCodeSpices:       core.WareSpices,
	wareCodeCocoa:        core.WareCocoa,
	wareCodeAlcohol:      core.WareAlcohol,
	wareCodeCloth:        core.WareCloth,
	wareCodeClothing:     core.WareClothing,
	wareCodeJewelry:      core.WareJewelry,
	wareCodeTool:         core.WareTool,
	wareCodeWood:         core.WareWood,
	wareCodeStones:       core.WareStones,
}

func importedWare(code uint16) core.Ware {
	return wareByCode[code]
}
