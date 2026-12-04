package forest

import (
	"fmt"
)

type Square struct {
	trees []*Tree
}

func (t Square) String() string {
	squarePrinter := ""

	for i, tree := range t.trees {
		squarePrinter += fmt.Sprint(tree)
		if i != len(t.trees)-1 {
			squarePrinter += ","
		}
	}

	return squarePrinter
}

func ConstructSquare(t1, t2, t3, t4 *Tree) *Square {
	return &Square{
		trees: sortSquareClockwise(t1, t2, t3, t4),
	}
}

func sortSquareClockwise(trees ...*Tree) []*Tree {
	start := 0
	for i := 1; i < len(trees); i++ {
		if trees[i].Y < trees[start].Y || (trees[i].Y == trees[start].Y && trees[i].X < trees[start].X) {
			start = i
		}
	}
	ordered := make([]*Tree, len(trees))
	for i := range trees {
		ordered[i] = trees[(start+i)%len(trees)]
	}
	return ordered
}
