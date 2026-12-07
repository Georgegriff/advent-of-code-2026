package main

import (
	"aoc/day-07/location"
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
	store := location.CreateLocator()
	for _, line := range lines {
		location := location.ParseLocation(line)
		store.AddLocation(location)
	}
	coordinates, location := store.Locate("SHOVEL")
	if coordinates == nil {
		log.Fatal("Could not find target location!")
	}
	return fmt.Sprintf("%s", location)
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
