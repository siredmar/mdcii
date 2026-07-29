package core

type EventKind int

const (
	EventPointerMove EventKind = iota
	EventPointerDown
	EventPointerUp
	EventWheel
	EventKeyDown
	EventTextInput
	EventCancel
)

type Event struct {
	Kind         EventKind
	Pointer      Point
	LocalPointer Point
	Button       PointerButton
	WheelY       float64
	Key          Key
	Text         []rune
}

type OutputKind int

const (
	Activate OutputKind = iota
	Toggle
	Select
	ValueChanged
)

type ValueKind int

const (
	NoValue ValueKind = iota
	BoolValue
	IntValue
	StringValue
	PointValue
)

type Value struct {
	Kind   ValueKind
	Bool   bool
	Int    int
	String string
	Point  Point
}

func Bool(value bool) Value      { return Value{Kind: BoolValue, Bool: value} }
func Int(value int) Value        { return Value{Kind: IntValue, Int: value} }
func String(value string) Value  { return Value{Kind: StringValue, String: value} }
func Position(value Point) Value { return Value{Kind: PointValue, Point: value} }

type Output struct {
	Source ID
	Kind   OutputKind
	Value  Value
}

type SignalKind int

const (
	ScrollBy SignalKind = iota
	ScrollTo
)

type Signal struct {
	Target ID
	Kind   SignalKind
	Int    int
}
