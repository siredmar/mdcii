package scenario

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestReadMetadata(t *testing.T) {
	mission := make([]byte, mission4RecordSize)
	copy(mission[mission4TextOffset:], []byte("Gr\xfcndet eine Siedlung.\r\n"))

	data := scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 1, 0}),
		chunkInt32("SZENE_RANKING", 2),
		chunkInt32("SZENE_KAMPAGNE", 3),
		chunkInt32("SZENE_MISSNR", 1),
		chunkData("AUFTRAG4", mission),
	)

	got, err := readMetadata(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.gameID != 1 || got.stars != 2 || got.campaign != 3 || got.mission != 1 {
		t.Fatalf("metadata = %+v", got)
	}
	if got.description != "Gr\u00fcndet eine Siedlung." {
		t.Fatalf("description = %q", got.description)
	}
	if got.category() != Campaign {
		t.Fatalf("category = %q, want campaign", got.category())
	}
}

func TestMetadataCategories(t *testing.T) {
	tests := []struct {
		name string
		data metadata
		want Category
	}{
		{name: "endless", data: metadata{gameID: endlessGameID, campaign: -1, mission: -1}, want: Endless},
		{name: "campaign", data: metadata{campaign: 0, mission: 2}, want: Campaign},
		{name: "original", data: metadata{campaign: -1, mission: 4}, want: Original},
		{name: "addon", data: metadata{campaign: -1, mission: -1}, want: Addon},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.data.category(); got != test.want {
				t.Fatalf("category = %q, want %q", got, test.want)
			}
		})
	}
}

func TestReadMetadataRejectsShortKnownChunk(t *testing.T) {
	_, err := readMetadata(scenarioData(
		chunkData("SZENE_GAMEID", []byte{0, 0, 1, 0}),
		chunkData("SZENE_RANKING", []byte{1, 2, 3}),
	))
	if err == nil || !strings.Contains(err.Error(), "want at least 4") {
		t.Fatalf("error = %v", err)
	}
}

func TestReadMetadataRequiresGameID(t *testing.T) {
	_, err := readMetadata(chunkInt32("SZENE_RANKING", 1))
	if err == nil || !strings.Contains(err.Error(), "SZENE_GAMEID") {
		t.Fatalf("error = %v", err)
	}
}

func chunkInt32(id string, value int32) []byte {
	data := make([]byte, 4)
	binary.LittleEndian.PutUint32(data, uint32(value))
	return chunkData(id, data)
}

func chunkData(id string, data []byte) []byte {
	result := make([]byte, 20+len(data))
	copy(result[:16], []byte(id))
	binary.LittleEndian.PutUint32(result[16:20], uint32(len(data)))
	copy(result[20:], data)
	return result
}

func scenarioData(parts ...[]byte) []byte {
	var result []byte
	for _, part := range parts {
		result = append(result, part...)
	}
	return result
}
