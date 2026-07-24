package buildings

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
)

func TestGenerateBuildingsSkipsDuplicateIDs(t *testing.T) {
	var logs bytes.Buffer
	previousLogOutput := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() {
		log.SetOutput(previousLogOutput)
	})

	first := buildingObject(20001, 42)
	duplicate := buildingObject(20001, 99)
	parsed := &cod.Cod{
		Objects: cod.Objects{
			Object: []*cod.Object{{
				Name:    "HAUS",
				Objects: []*cod.Object{first, duplicate},
			}},
		},
	}

	buildings, err := NewBuildings(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if len(buildings.BuildingsVector) != 1 {
		t.Fatalf("building count = %d, want 1", len(buildings.BuildingsVector))
	}
	if got := buildings.Buildings[1]; got == nil || got.Gfx != 42 {
		t.Fatalf("building 1 = %+v, want first entry with gfx 42", got)
	}
	if !strings.Contains(logs.String(), "warning: duplicate haeuser building ID 1; skipping later entry") {
		t.Fatalf("log output = %q, want duplicate ID warning", logs.String())
	}
}

func buildingObject(id, gfx int32) *cod.Object {
	return &cod.Object{
		Variables: &cod.Variables{
			Variable: []*cod.Variable{
				{Name: "Id", Value: &cod.Variable_ValueInt{ValueInt: id}},
				{Name: "Gfx", Value: &cod.Variable_ValueInt{ValueInt: gfx}},
			},
		},
	}
}
