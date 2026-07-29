package scenario

import (
	"fmt"
	"sort"
	"strings"

	"github.com/siredmar/mdcii-engine/internal/anno1602/cod"
)

type Scenario struct {
	Difficulty  int
	Text        []string
	SpecialText []string
}

func New(source *cod.Cod) (*Scenario, error) {
	root := objectByName(source, "SZENE")
	if root == nil {
		return nil, fmt.Errorf("COD has no SZENE object")
	}
	definition := childByName(root, "0")
	if definition == nil {
		return nil, fmt.Errorf("SZENE has no scenario object 0")
	}

	result := &Scenario{}
	if difficulty := variableByName(definition, "Complevel"); difficulty != nil {
		value, ok := difficulty.Value.(*cod.Variable_ValueInt)
		if !ok {
			return nil, fmt.Errorf("Complevel is not an integer")
		}
		result.Difficulty = int(value.ValueInt)
	}

	var err error
	result.Text, err = indexedStrings(variableByName(definition, "Text"), "Text")
	if err != nil {
		return nil, err
	}
	result.SpecialText, err = indexedStrings(variableByName(definition, "Spezialtxt"), "Spezialtxt")
	if err != nil {
		return nil, err
	}
	return result, nil
}

func objectByName(source *cod.Cod, name string) *cod.Object {
	if source == nil {
		return nil
	}
	for _, object := range source.Objects.Object {
		if object.Name == name {
			return object
		}
	}
	return nil
}

func childByName(parent *cod.Object, name string) *cod.Object {
	for _, object := range parent.Objects {
		if object.Name == name {
			return object
		}
	}
	return nil
}

func variableByName(object *cod.Object, name string) *cod.Variable {
	if object.Variables == nil {
		return nil
	}
	for _, variable := range object.Variables.Variable {
		if variable.Name == name {
			return variable
		}
	}
	return nil
}

type indexedString struct {
	index int
	value string
}

func indexedStrings(variable *cod.Variable, name string) ([]string, error) {
	if variable == nil {
		return nil, nil
	}
	array, ok := variable.Value.(*cod.Variable_ValueArray)
	if !ok || array.ValueArray == nil {
		return nil, fmt.Errorf("%s is not an array", name)
	}
	values := array.ValueArray.Value
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("%s has %d values, want index/text pairs", name, len(values))
	}

	lines := make([]indexedString, 0, len(values)/2)
	for index := 0; index < len(values); index += 2 {
		lineIndex, ok := values[index].Value.(*cod.Value_ValueInt)
		if !ok {
			return nil, fmt.Errorf("%s value %d is not a line index", name, index)
		}
		lineText, ok := values[index+1].Value.(*cod.Value_ValueString)
		if !ok {
			return nil, fmt.Errorf("%s value %d is not line text", name, index+1)
		}
		lines = append(lines, indexedString{index: int(lineIndex.ValueInt), value: trimQuotes(lineText.ValueString)})
	}
	sort.SliceStable(lines, func(left, right int) bool { return lines[left].index < lines[right].index })

	result := make([]string, len(lines))
	for index, line := range lines {
		result[index] = line.value
	}
	return result, nil
}

func trimQuotes(value string) string {
	if strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) && len(value) >= 2 {
		return value[1 : len(value)-1]
	}
	return value
}
