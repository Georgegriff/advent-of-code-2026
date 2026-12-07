package location

import (
	"fmt"
)

type PositionKind interface {
	Kind() ValueType
	String() string
}

type ValueType int

const (
	COORDS ValueType = iota
	OFFSET
	BETWEEN
)

type Coordinates struct {
	X int
	Y int
}

func (c Coordinates) Kind() ValueType { return COORDS }

func (c Coordinates) String() string { return fmt.Sprintf("at %d,%d", c.X, c.Y) }

type Offset struct {
	FromID  string
	XOffset int
	YOffset int
}

func (o Offset) Kind() ValueType { return OFFSET }

func (o Offset) String() string {
	return fmt.Sprintf("%+d,%d from %+s", o.XOffset, o.YOffset, o.FromID)
}

type Between struct {
	Type   ValueType
	FromID string
	ToID   string
}

func (b Between) Kind() ValueType { return BETWEEN }

func (b Between) String() string { return fmt.Sprintf("between %s and %s", b.FromID, b.ToID) }

type Location struct {
	ID   string
	Kind PositionKind
}

func (l *Location) String() string {
	return fmt.Sprintf("%s is %s", l.ID, l.Kind)
}
