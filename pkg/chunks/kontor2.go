package chunks

import (
	"encoding/binary"
	"fmt"
)

const (
	Kontor2GroupSize        = 1004
	Kontor2RecordSize       = 251
	Kontor2StockRecordIndex = 1
	Kontor2StockSlotSize    = 20
	Kontor2StockSlotCount   = 13
	Kontor2StockUnitsPerTon = 16
)

type Kontor2 struct {
	Entries []Kontor2Entry
}

type Kontor2Entry struct {
	IslandNumber int
	LocalX       int
	LocalY       int
	Variant      int
	StockSlots   []Kontor2StockSlot
}

type Kontor2StockSlot struct {
	Slot      int
	WareCode  uint16
	RawAmount uint16
}

func (s Kontor2StockSlot) Tons() float64 {
	return float64(s.RawAmount) / Kontor2StockUnitsPerTon
}

func NewKontor2(c *Chunk) (*Kontor2, error) {
	if c.Id != "KONTOR2" {
		return nil, fmt.Errorf("chunk id = %q, want KONTOR2", c.Id)
	}
	if c.Length%Kontor2GroupSize != 0 {
		return nil, fmt.Errorf("KONTOR2 length %d is not divisible by %d", c.Length, Kontor2GroupSize)
	}

	k := &Kontor2{}
	for offset := 0; offset < c.Length; offset += Kontor2GroupSize {
		entry := Kontor2Entry{
			IslandNumber: int(c.Data[offset]),
			LocalX:       int(c.Data[offset+1]),
			LocalY:       int(c.Data[offset+2]),
			Variant:      int(c.Data[offset+3]),
		}
		stockOffset := offset + Kontor2RecordSize*Kontor2StockRecordIndex
		for slot := 0; slot < Kontor2StockSlotCount; slot++ {
			slotOffset := stockOffset + slot*Kontor2StockSlotSize
			if slotOffset+11 > stockOffset+Kontor2RecordSize {
				break
			}
			amount := binary.LittleEndian.Uint16(c.Data[slotOffset+5 : slotOffset+7])
			wareCode := binary.LittleEndian.Uint16(c.Data[slotOffset+9 : slotOffset+11])
			if wareCode == 0 {
				continue
			}
			entry.StockSlots = append(entry.StockSlots, Kontor2StockSlot{
				Slot:      slot,
				WareCode:  wareCode,
				RawAmount: amount,
			})
		}
		k.Entries = append(k.Entries, entry)
	}
	return k, nil
}
