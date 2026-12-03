package main

import (
	"aoc/day-03/forest"
	"aoc/readfile"
	"fmt"
	"log"
	"os"
	"time"
)

func Solve(path string) int {
	lines, err := readfile.Lines(path)
	if err != nil {
		log.Fatal(err)
	}

	grid := forest.CreateGrid(lines)
	store := forest.CreateSquareStore()
	for _, tree := range grid.Trees() {
		for _, topRightCandidate := range grid.TreesOnY(tree.Y) {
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
			bottomRight := grid.FindTree(topRightCandidate.X, tree.Y+size)
			if bottomRight == nil {
				continue
			}
			bottomLeft := grid.FindTree(tree.X, topRightCandidate.Y+size)
			if bottomLeft == nil {
				continue
			}
			// to find a square, all sides now must be the same length so look for

			square := forest.ConstructSquare(tree, topRightCandidate, bottomRight, bottomLeft)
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
