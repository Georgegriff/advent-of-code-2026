package main

import (
	"aoc/readfile"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

var TREE = "#"

func FindTree(c1, c2 int, lookup map[int]map[int]*Tree) *Tree {
	candidate := lookup[c1]
	if candidate == nil {
		return nil

	}
	return candidate[c2]
}

func Solve(path string) int {
	lines, err := readfile.Lines(path)
	if err != nil {
		log.Fatal(err)
	}
	// yMax := len(lines) - 1
	// xMax := len(lines[0]) - 1
	yPos := -1
	byXY := map[int]map[int]*Tree{} // byXY[x][y]
	byYX := map[int]map[int]*Tree{} // byYX[y][x]
	var trees []*Tree

	for _, line := range lines {
		yPos++
		chars := strings.Split(line, "")

		for xPos, value := range chars {
			if value == TREE {
				tree := MakeTree(xPos, yPos)
				trees = append(trees, tree)
				if byXY[tree.X] == nil {
					byXY[tree.X] = map[int]*Tree{}
				}
				if byYX[tree.Y] == nil {
					byYX[tree.Y] = map[int]*Tree{}
				}
				byXY[tree.X][tree.Y] = tree
				byYX[tree.Y][tree.X] = tree
			}
		}
	}

	// fmt.Print(PrintGrid(byXY, xMax, yMax))
	// fmt.Println()
	store := CreateSquareStore()
	for _, tree := range trees {

		treesInSameY := byYX[tree.Y]

		for _, topRightCandidate := range treesInSameY {
			if topRightCandidate == tree {
				continue
			}

			// to be a valid top right, X must be > tree.X
			if topRightCandidate.X <= tree.X {
				continue
			}

			size := topRightCandidate.X - tree.X
			// topRight (topRightCandidate.X, tree.Y)
			// bottomRight (topRightCandidate.X, tree.Y + size)
			// bottomLeft (tree.X, topRightCandidate.Y + size)
			bottomRight := FindTree(topRightCandidate.X, tree.Y+size, byXY)
			if bottomRight == nil {
				continue
			}
			bottomLeft := FindTree(tree.X, topRightCandidate.Y+size, byXY)
			if bottomLeft == nil {
				continue
			}
			// to find a square, all sides now must be the same length so look for

			square := ConstructSquare(tree, topRightCandidate, bottomRight, bottomLeft)
			store.Add(square)

		}

	}

	return store.Count()
}

func main() {
	path := "../inputs/test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	start := time.Now()
	fmt.Printf("The answer is %d\n", Solve(path))
	fmt.Printf("Time taken: %s\n", time.Since(start).Round(time.Millisecond))
}
