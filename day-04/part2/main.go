package main

import (
	"aoc/readfile"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func lengthFits(barcode []rune, length int) bool {
	for column := 0; column < length; column++ {
		var expected rune
		seen := false
		for position := column; position < len(barcode); position += length {
			letter := barcode[position]
			if letter == '?' {
				continue
			}
			if !seen {
				expected = letter
				seen = true
				continue
			}
			if letter != expected {
				return false
			}
		}
	}
	return true
}

func fewestInstructions(barcode string) int {
	runes := []rune(barcode)
	for currentLength := 1; currentLength <= len(runes); currentLength++ {
		if lengthFits(runes, currentLength) {
			return currentLength
		}
	}
	return len(runes)
}

func Solve(path string) int {
	lines, err := readfile.Lines(path)
	if err != nil {
		log.Fatal(err)
	}
	singleBarcode := strings.Join(lines, "")

	return fewestInstructions(singleBarcode)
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
