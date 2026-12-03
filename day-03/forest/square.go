package forest

import "fmt"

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
	minX, maxX := trees[0].X, trees[0].X
	minY, maxY := trees[0].Y, trees[0].Y
	for _, t := range trees[1:] {
		minX, maxX = min(minX, t.X), max(maxX, t.X)
		minY, maxY = min(minY, t.Y), max(maxY, t.Y)
	}
	byPos := map[[2]int]*Tree{}
	for _, t := range trees {
		byPos[[2]int{t.X, t.Y}] = t
	}
	return []*Tree{
		byPos[[2]int{minX, minY}], // top left
		byPos[[2]int{maxX, minY}], // top right
		byPos[[2]int{maxX, maxY}], // bottom right
		byPos[[2]int{minX, maxY}], // bottom left
	}
}
