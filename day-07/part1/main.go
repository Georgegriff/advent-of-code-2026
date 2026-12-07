package main

import (
	"aoc/day-07/location"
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
	_ = lines
	location := location.ParseLocation("B is +17,-161 from A")
	fmt.Print(location)
	return 0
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
