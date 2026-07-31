package cod

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseAppendsRepeatedStandardArrays(t *testing.T) {
	parsed := parseTestCOD(t, `
Objekt: SZENE
	Text: 0, "first line"
	Text: 1, "second line, with comma"
	Text: 2, "third line ends with-"
  Insel: 0, 170, 50
  Insel: 1, 120, 130, NORD
EndObj
`)

	root := parsed.Objects.Object[0]
	text := parsed.GetVariableFromObject(root, "Text").GetValueArray().GetValue()
	if len(text) != 6 {
		t.Fatalf("Text value count = %d, want 6", len(text))
	}
	if text[0].GetValueInt() != 0 || text[1].GetValueString() != `"first line"` ||
		text[2].GetValueInt() != 1 || text[3].GetValueString() != `"second line, with comma"` ||
		text[4].GetValueInt() != 2 || text[5].GetValueString() != `"third line ends with-"` {
		t.Fatalf("Text values = %#v", text)
	}

	islands := parsed.GetVariableFromObject(root, "Insel").GetValueArray().GetValue()
	if len(islands) != 7 {
		t.Fatalf("Insel value count = %d, want 7", len(islands))
	}
	if islands[0].GetValueInt() != 0 || islands[1].GetValueInt() != 170 || islands[2].GetValueInt() != 50 ||
		islands[3].GetValueInt() != 1 || islands[4].GetValueInt() != 120 || islands[5].GetValueInt() != 130 ||
		islands[6].GetValueString() != "NORD" {
		t.Fatalf("Insel values = %#v", islands)
	}
}

func TestParseStillAppendsRepeatedKeyValueArrays(t *testing.T) {
	parsed := parseTestCOD(t, `
Objekt: SZENE
  Ware: HOLZ, 50
  Ware: NAHRUNG, 10
EndObj
`)

	values := parsed.GetVariableFromObject(parsed.Objects.Object[0], "Ware").GetValueArray().GetValue()
	if len(values) != 2 {
		t.Fatalf("Ware value count = %d, want 2", len(values))
	}
	if got := values[0].GetValueKeyValue(); got.GetKey() != "HOLZ" || got.GetValueString() != "50" {
		t.Fatalf("Ware[0] = %#v", got)
	}
	if got := values[1].GetValueKeyValue(); got.GetKey() != "NAHRUNG" || got.GetValueString() != "10" {
		t.Fatalf("Ware[1] = %#v", got)
	}
}

func TestParseReplacesInheritedArrayBeforeAppendingLocalValues(t *testing.T) {
	parsed := parseTestCOD(t, `
Objekt: HAUS
  Size: 1, 1
EndObj
`)

	root := parsed.Objects.Object[0]
	parsed.Intern.currentObject = root
	parsed.Intern.localArrayAssignments = map[*Object]map[string]bool{}
	if ok, err := parsed.handleStandardArray("Size: 4, 3"); !ok || err != nil {
		t.Fatalf("first local Size assignment: ok=%v err=%v", ok, err)
	}
	if ok, err := parsed.handleStandardArray("Size: 6, 5"); !ok || err != nil {
		t.Fatalf("second local Size assignment: ok=%v err=%v", ok, err)
	}

	size := parsed.GetVariableFromObject(root, "Size").GetValueArray().GetValue()
	if len(size) != 4 {
		t.Fatalf("Size value count = %d, want 4", len(size))
	}
	if size[0].GetValueInt() != 4 || size[1].GetValueInt() != 3 ||
		size[2].GetValueInt() != 6 || size[3].GetValueInt() != 5 {
		t.Fatalf("Size values = %#v, want [4 3 6 5]", size)
	}
}

func TestSplitArrayValuesKeepsQuotedCommas(t *testing.T) {
	values := splitArrayValues(`3, "sind rar, und machtlos"`)
	if len(values) != 2 || values[0] != "3" || values[1] != `"sind rar, und machtlos"` {
		t.Fatalf("splitArrayValues() = %#v", values)
	}
}

func parseTestCOD(t *testing.T, content string) *Cod {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.cod")
	if err := os.WriteFile(path, []byte(content+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	parsed, err := NewCod(path, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := parsed.Parse(); err != nil {
		t.Fatal(err)
	}
	return parsed
}
