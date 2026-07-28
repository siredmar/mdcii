package scenario

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/siredmar/mdcii-engine/internal/anno1602/chunks"
)

const (
	endlessGameID      = 0x68A8
	mission4RecordSize = 2244
	mission4TextOffset = 104
	mission4TextSize   = 2048
)

type metadata struct {
	hasGameID   bool
	gameID      uint16
	stars       int
	campaign    int
	mission     int
	description string
}

func readMetadata(data []byte) (metadata, error) {
	parsed, err := chunks.ParseChunks(data)
	if err != nil {
		return metadata{}, err
	}

	result := metadata{stars: -1, campaign: -1, mission: -1}
	for _, chunk := range parsed {
		switch chunk.Id {
		case "SZENE_GAMEID":
			if len(chunk.Data) < 4 {
				return metadata{}, shortChunk(chunk.Id, 4, len(chunk.Data))
			}
			result.gameID = binary.LittleEndian.Uint16(chunk.Data[2:4])
			result.hasGameID = true
		case "SZENE_RANKING":
			if len(chunk.Data) < 4 {
				return metadata{}, shortChunk(chunk.Id, 4, len(chunk.Data))
			}
			result.stars = int(int32(binary.LittleEndian.Uint32(chunk.Data[:4])))
		case "SZENE_KAMPAGNE":
			if len(chunk.Data) < 4 {
				return metadata{}, shortChunk(chunk.Id, 4, len(chunk.Data))
			}
			result.campaign = signedValue(chunk.Data[:4])
		case "SZENE_MISSNR":
			if len(chunk.Data) < 4 {
				return metadata{}, shortChunk(chunk.Id, 4, len(chunk.Data))
			}
			result.mission = signedValue(chunk.Data[:4])
		case "AUFTRAG4":
			description, parseErr := missionDescription(chunk.Data)
			if parseErr != nil {
				return metadata{}, parseErr
			}
			result.description = description
		}
	}
	if !result.hasGameID {
		return metadata{}, fmt.Errorf("scenario is missing SZENE_GAMEID chunk")
	}
	return result, nil
}

func (m metadata) category() Category {
	if m.gameID == endlessGameID {
		return Endless
	}
	if m.campaign >= 0 {
		return Campaign
	}
	if m.mission >= 0 {
		return Original
	}
	return Addon
}

func missionDescription(data []byte) (string, error) {
	if len(data) < mission4RecordSize {
		return "", shortChunk("AUFTRAG4", mission4RecordSize, len(data))
	}
	text := data[mission4TextOffset : mission4TextOffset+mission4TextSize]
	if end := indexByte(text, 0); end >= 0 {
		text = text[:end]
	}
	return strings.TrimSpace(latin1(text)), nil
}

func signedValue(data []byte) int {
	return int(int32(binary.LittleEndian.Uint32(data)))
}

func indexByte(data []byte, wanted byte) int {
	for index, value := range data {
		if value == wanted {
			return index
		}
	}
	return -1
}

func latin1(data []byte) string {
	runes := make([]rune, len(data))
	for index, value := range data {
		runes[index] = rune(value)
	}
	return string(runes)
}

func shortChunk(id string, want, got int) error {
	return fmt.Errorf("%s chunk is %d bytes, want at least %d", id, got, want)
}
