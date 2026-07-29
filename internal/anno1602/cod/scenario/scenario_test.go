package scenario

import (
	"testing"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
)

func TestNewExtractsOrderedScenarioTextAndDifficulty(t *testing.T) {
	parsed := testCOD(
		&cod.Variable{Name: "Complevel", Value: &cod.Variable_ValueInt{ValueInt: 2}},
		arrayVariable("Text",
			intValue(2), stringValue(`"third line"`),
			intValue(0), stringValue(`"first line"`),
			intValue(1), stringValue(`""`),
		),
		arrayVariable("Spezialtxt", intValue(0), stringValue(`"* special"`)),
	)

	got, err := New(parsed)
	if err != nil {
		t.Fatal(err)
	}
	if got.Difficulty != 2 {
		t.Fatalf("difficulty = %d, want 2", got.Difficulty)
	}
	wantText := []string{"first line", "", "third line"}
	if !equalStrings(got.Text, wantText) {
		t.Fatalf("text = %#v, want %#v", got.Text, wantText)
	}
	if !equalStrings(got.SpecialText, []string{"* special"}) {
		t.Fatalf("special text = %#v", got.SpecialText)
	}
}

func TestNewAcceptsScenarioWithoutTextOrDifficulty(t *testing.T) {
	got, err := New(testCOD())
	if err != nil {
		t.Fatal(err)
	}
	if got.Difficulty != 0 || len(got.Text) != 0 || len(got.SpecialText) != 0 {
		t.Fatalf("scenario = %+v", got)
	}
}

func TestNewRejectsMalformedScenarioDefinitions(t *testing.T) {
	tests := []struct {
		name   string
		source *cod.Cod
	}{
		{name: "missing root", source: &cod.Cod{}},
		{name: "missing definition", source: &cod.Cod{Objects: cod.Objects{Object: []*cod.Object{{Name: "SZENE"}}}}},
		{name: "odd text values", source: testCOD(arrayVariable("Text", intValue(0)))},
		{name: "bad text index", source: testCOD(arrayVariable("Text", stringValue(`"0"`), stringValue(`"line"`)))},
		{name: "bad text value", source: testCOD(arrayVariable("Text", intValue(0), intValue(1)))},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := New(test.source); err == nil {
				t.Fatal("New() succeeded")
			}
		})
	}
}

func testCOD(variables ...*cod.Variable) *cod.Cod {
	return &cod.Cod{Objects: cod.Objects{Object: []*cod.Object{{
		Name: "SZENE",
		Objects: []*cod.Object{{
			Name: "0", Variables: &cod.Variables{Variable: variables},
		}},
	}}}}
}

func arrayVariable(name string, values ...*cod.Value) *cod.Variable {
	return &cod.Variable{Name: name, Value: &cod.Variable_ValueArray{ValueArray: &cod.ArrayValue{Value: values}}}
}

func intValue(value int32) *cod.Value {
	return &cod.Value{Value: &cod.Value_ValueInt{ValueInt: value}}
}

func stringValue(value string) *cod.Value {
	return &cod.Value{Value: &cod.Value_ValueString{ValueString: value}}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
