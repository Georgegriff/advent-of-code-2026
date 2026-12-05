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
	button := microwave.CreateButton("[oct]")
	if button.Press("123") != "173" {
		panic("Nope!")
	}
	path := "../inputs/test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	start := time.Now()
	fmt.Printf("The answer is %d\n", Solve(path))
	fmt.Printf("Time taken: %s\n", time.Since(start).Round(time.Millisecond))
}
