package main

import (
	"aoc/readfile"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func removeCharAt(s string, index int) string {
	runes := []rune(s)
	if index < 0 || index >= len(runes) {
		return s
	}
	return string(append(runes[:index], runes[index+1:]...))
}

func indexOfChar(s string, target rune) int {
	runeIdx := 0
	for _, r := range s {
		if r == target {
			return runeIdx
		}
		runeIdx++
	}
	return -1
}

func stringToIndexMap(s string) map[string]int {
	indexMap := make(map[string]int, len(s))
	i := 0
	for _, r := range s {
		indexMap[string(r)] = i
		i++
	}
	return indexMap
}

func Solve(path string) int {
	wayPointRoute := "roygbv"
	wayPointsSize := len(wayPointRoute)
	wayPointIndices := stringToIndexMap("roygbv")
	lines, err := readfile.Lines(path)
	if err != nil {
		log.Fatal(err)
	}
	program := lines[0]
	distanceTraveled := 0
	var previousWayPoint string = "r"
	var programLeft = program
	var newProgramBuilder strings.Builder
	for len(programLeft) > 0 {
		selfIndex := wayPointIndices[previousWayPoint]

		offsetN := 0
		for {
			indexLookUpValue := selfIndex + offsetN
			if indexLookUpValue < 0 {
				indexLookUpValue = wayPointsSize + indexLookUpValue
			}
			charAtIndex := wayPointRoute[indexLookUpValue]
			lookUp := indexOfChar(programLeft, rune(charAtIndex))
			if lookUp != -1 {
				newChar := programLeft[lookUp]
				newProgramBuilder.WriteByte(newChar)
				programLeft = removeCharAt(programLeft, lookUp)
				traveled := wayPointsSize + offsetN

				distanceTraveled += traveled
				previousWayPoint = string(newChar)
				break
			} else {
				offsetN -= 1
			}
		}

	}
	programResult := newProgramBuilder.String()
	fmt.Printf("previous %s, new %s\n", program, programResult)
	return distanceTraveled
}

func main() {
	path := "../inputs/testp2.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	start := time.Now()
	fmt.Printf("The answer is %d\n", Solve(path))
	fmt.Printf("Time taken: %s\n", time.Since(start).Round(time.Millisecond))
}
