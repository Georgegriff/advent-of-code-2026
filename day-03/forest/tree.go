package forest

import "fmt"

type Tree struct {
	X, Y int
}

func (t Tree) String() string {
	return fmt.Sprintf("[%d,%d]", t.X, t.Y)
}

func MakeTree(x, y int) *Tree {
	return &Tree{
		X: x, Y: y,
	}
}
