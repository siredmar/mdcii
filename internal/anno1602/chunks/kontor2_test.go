package chunks

import "testing"

const (
	testKontor2FoodCode      uint16 = 0x0433
	testKontor2ToolCode      uint16 = 0x0203
	testKontor2StonesCode    uint16 = 0x0201
	testKontor2SugarCaneCode uint16 = 0x05e7
)

func TestKontor2ParsesEntryHeaderAndStockSlots(t *testing.T) {
	data := make([]byte, Kontor2GroupSize)
	data[0] = 16
	data[1] = 58
	data[2] = 42
	data[3] = 1

	writeKontor2StockSlot(data, 14, testKontor2FoodCode, 352)
	writeKontor2StockSlot(data, 22, testKontor2ToolCode, 800)
	writeKontor2StockSlot(data, 24, testKontor2StonesCode, 32)
	writeKontor2StockSlot(data, 25, testKontor2SugarCaneCode, 0)

	k, err := NewKontor2(&Chunk{Id: "KONTOR2", Length: len(data), Data: data})
	if err != nil {
		t.Fatal(err)
	}
	if len(k.Entries) != 1 {
		t.Fatalf("entries = %d, want 1", len(k.Entries))
	}
	entry := k.Entries[0]
	if entry.IslandNumber != 16 || entry.LocalX != 58 || entry.LocalY != 42 || entry.Variant != 1 {
		t.Fatalf("entry header = %+v, want island 16 pos 58,42 variant 1", entry)
	}
	if len(entry.StockSlots) != 4 {
		t.Fatalf("stock slots = %d, want 4", len(entry.StockSlots))
	}
	if slot := entry.StockSlots[0]; slot.Slot != 14 || slot.WareCode != testKontor2FoodCode || slot.RawAmount != 352 || slot.Tons() != 22 {
		t.Fatalf("slot 14 = %+v tons %.2f, want food 352 raw / 22 tons", slot, slot.Tons())
	}
	if slot := entry.StockSlots[1]; slot.Slot != 22 || slot.WareCode != testKontor2ToolCode || slot.RawAmount != 800 || slot.Tons() != 50 {
		t.Fatalf("slot 22 = %+v tons %.2f, want tools 800 raw / 50 tons", slot, slot.Tons())
	}
	if slot := entry.StockSlots[2]; slot.Slot != 24 || slot.WareCode != testKontor2StonesCode || slot.RawAmount != 32 || slot.Tons() != 2 {
		t.Fatalf("slot 24 = %+v tons %.2f, want stones 32 raw / 2 tons", slot, slot.Tons())
	}
	if slot := entry.StockSlots[3]; slot.Slot != 25 || slot.WareCode != testKontor2SugarCaneCode || slot.RawAmount != 0 || slot.Tons() != 0 {
		t.Fatalf("slot 25 = %+v tons %.2f, want registered zero-stock sugar cane", slot, slot.Tons())
	}
}

func TestKontor2RejectsUnexpectedLength(t *testing.T) {
	if _, err := NewKontor2(&Chunk{Id: "KONTOR2", Length: 1, Data: []byte{0}}); err == nil {
		t.Fatal("expected length error")
	}
}

func writeKontor2StockSlot(data []byte, slot int, wareCode uint16, amount uint16) {
	slotOffset := 4 + slot*Kontor2StockSlotSize
	data[slotOffset+12] = byte(amount)
	data[slotOffset+13] = byte(amount >> 8)
	data[slotOffset+16] = byte(wareCode)
	data[slotOffset+17] = byte(wareCode >> 8)
}
