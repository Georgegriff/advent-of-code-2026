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
		for _, tree2 := range grid.Trees() {
			if tree == tree2 {
				continue
			}
			// find the direction vector between self another another point
			// vectors of a sqaure/rotated square at the following

			// example rotated sq vectors
			// 3,1, -1,3, -3,-1, 1,-3
			// 2,2, -2,2, -2,-2, 2,-2

			// points 1->2, 2->3, 3->4 vectors
			// a,b, -b,a, -a,-b, b, -a

			a := tree2.X - tree.X
			b := tree2.Y - tree.Y

			tree3 := grid.FindTree(tree2.X+(-1*b), tree2.Y+a)
			if tree3 == nil {
				continue
			}

			tree4 := grid.FindTree(tree3.X+(-1*a), tree3.Y+(-1*b))

			if tree4 == nil {
				continue
			}

			loopback := grid.FindTree(tree4.X+b, tree4.Y+(-1*a))

			if tree == loopback {
				square := forest.ConstructSquare(tree, tree2, tree3, tree4)
				// store sorts points internally and hashes the points into a string for uniqueness
				store.Add(square)
			}

			// if at final point back at tree, found it

			// (sqrt(a^2+b^2)), check if all side have same magnitude
			// think of square
			// 4,0,0,4,-4,0,0,-4
		}

	}

	return store.Count()
}

func main() {
	path := "../inputs/part2-test2.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	start := time.Now()
	fmt.Printf("The answer is %d\n", Solve(path))
	fmt.Printf("Time taken: %s\n", time.Since(start).Round(time.Millisecond))
}
