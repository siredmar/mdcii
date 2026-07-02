package chunks

import "testing"

func TestKontor2ParsesEntryHeaderAndStockSlots(t *testing.T) {
	data := make([]byte, Kontor2GroupSize)
	data[0] = 16
	data[1] = 58
	data[2] = 42
	data[3] = 1

	stockOffset := Kontor2RecordSize * Kontor2StockRecordIndex
	writeKontor2StockSlot(data, stockOffset, 0, 0x0433, 352)
	writeKontor2StockSlot(data, stockOffset, 10, 0x0203, 800)
	writeKontor2StockSlot(data, stockOffset, 12, 0x0201, 32)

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
	if len(entry.StockSlots) != 3 {
		t.Fatalf("stock slots = %d, want 3", len(entry.StockSlots))
	}
	if slot := entry.StockSlots[0]; slot.Slot != 0 || slot.WareCode != 0x0433 || slot.RawAmount != 352 || slot.Tons() != 22 {
		t.Fatalf("slot 0 = %+v tons %.2f, want food 352 raw / 22 tons", slot, slot.Tons())
	}
	if slot := entry.StockSlots[1]; slot.Slot != 10 || slot.WareCode != 0x0203 || slot.RawAmount != 800 || slot.Tons() != 50 {
		t.Fatalf("slot 10 = %+v tons %.2f, want tools 800 raw / 50 tons", slot, slot.Tons())
	}
	if slot := entry.StockSlots[2]; slot.Slot != 12 || slot.WareCode != 0x0201 || slot.RawAmount != 32 || slot.Tons() != 2 {
		t.Fatalf("slot 12 = %+v tons %.2f, want stones 32 raw / 2 tons", slot, slot.Tons())
	}
}

func TestKontor2RejectsUnexpectedLength(t *testing.T) {
	if _, err := NewKontor2(&Chunk{Id: "KONTOR2", Length: 1, Data: []byte{0}}); err == nil {
		t.Fatal("expected length error")
	}
}

func writeKontor2StockSlot(data []byte, stockOffset, slot int, wareCode, amount uint16) {
	slotOffset := stockOffset + slot*Kontor2StockSlotSize
	data[slotOffset+5] = byte(amount)
	data[slotOffset+6] = byte(amount >> 8)
	data[slotOffset+9] = byte(wareCode)
	data[slotOffset+10] = byte(wareCode >> 8)
}
