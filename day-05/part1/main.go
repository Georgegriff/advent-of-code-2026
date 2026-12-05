package main

import (
	"aoc/day-05/microwave"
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
	return 0
}

func main() {
	buttons := microwave.CreateButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	fmt.Print(buttons)
	path := "../inputs/test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	start := time.Now()
	fmt.Printf("The answer is %d\n", Solve(path))
	fmt.Printf("Time taken: %s\n", time.Since(start).Round(time.Millisecond))
}
