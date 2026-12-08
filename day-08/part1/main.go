package main

import (
	"aoc/day-08/password"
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
	generator := password.ParseGenerator(lines)
	return generator.Generate()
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
