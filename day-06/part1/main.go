package main

import (
	"aoc/day-06/graph"
	"aoc/readfile"
	"fmt"
	"log"
	"os"
	"time"
)

func Solve(path string) string {
	lines, err := readfile.Lines(path)
	if err != nil {
		log.Fatal(err)
	}
	nmap := graph.MakeMap()

	for _, line := range lines {
		nmap.ProcessInput(line)
	}

	middlePoint := nmap.FindMiddlePoint()

	if middlePoint == nil {
		return ""
	}

	return middlePoint.ID
}

func main() {

	path := "../inputs/test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	start := time.Now()
	fmt.Printf("The answer is %s\n", Solve(path))
	fmt.Printf("Time taken: %s\n", time.Since(start).Round(time.Millisecond))
}
