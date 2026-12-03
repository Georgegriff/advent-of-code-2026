package forest

import "strings"

const treeCell = "#"

type Grid struct {
	byXY       map[int]map[int]*Tree
	byYX       map[int]map[int]*Tree
	trees      []*Tree
	xMax, yMax int
}

func CreateGrid(lines []string) *Grid {
	grid := &Grid{
		byXY: map[int]map[int]*Tree{},
		byYX: map[int]map[int]*Tree{},
	}
	if len(lines) == 0 {
		grid.yMax = -1
		grid.xMax = -1
		return grid
	}

	grid.yMax = len(lines) - 1
	grid.xMax = len(lines[0]) - 1

	for yPos, line := range lines {
		for xPos, value := range strings.Split(line, "") {
			if value != treeCell {
				continue
			}
			tree := MakeTree(xPos, yPos)
			grid.trees = append(grid.trees, tree)
			if grid.byXY[tree.X] == nil {
				grid.byXY[tree.X] = map[int]*Tree{}
			}
			if grid.byYX[tree.Y] == nil {
				grid.byYX[tree.Y] = map[int]*Tree{}
			}
			grid.byXY[tree.X][tree.Y] = tree
			grid.byYX[tree.Y][tree.X] = tree
		}
	}

	return grid
}

func (g *Grid) Trees() []*Tree {
	return g.trees
}

func (g *Grid) TreesOnY(y int) map[int]*Tree {
	return g.byYX[y]
}

func (g *Grid) FindTree(x, y int) *Tree {
	column := g.byXY[x]
	if column == nil {
		return nil
	}
	return column[y]
}

func (g *Grid) PrintGrid() string {
	var printer strings.Builder
	printer.WriteByte('\n')
	for y := 0; y <= g.yMax; y++ {
		for x := 0; x <= g.xMax; x++ {
			if g.FindTree(x, y) != nil {
				printer.WriteByte('#')
			} else {
				printer.WriteByte('.')
			}
		}
		if y != g.yMax {
			printer.WriteByte('\n')
		}
	}
	return printer.String()
}
