package location

type PositionKind interface {
	Kind() ValueType
}

type ValueType int

const (
	COORDS ValueType = iota
	OFFSET
	BETWEEN
)

type Coordinates struct {
	x int
	y int
}

func (c Coordinates) Kind() ValueType { return COORDS }

type Offset struct {
	FromID  string
	XOffset int
	YOffset int
}

func (o Offset) Kind() ValueType { return OFFSET }

type Between struct {
	Type      ValueType
	FromLabel string
	ToLabel   string
}

func (b Between) Kind() ValueType { return BETWEEN }

type Location struct {
	ID   string
	Kind PositionKind
}

func (l *Location) FindCoordinates() *Coordinates {
	return nil
}
