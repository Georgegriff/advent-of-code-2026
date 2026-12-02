package main

import (
	"aoc/readfile"
	"fmt"
	"log"
	"os"
	"time"
)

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
	for _, waypointIndex := range program {
		waypoint := string(waypointIndex)

		newIndex := wayPointIndices[waypoint]
		currentIndex := wayPointIndices[previousWayPoint]
		if newIndex <= currentIndex {
			// need to jump over
			jumpToR := wayPointsSize - currentIndex
			distanceTraveled += jumpToR
			previousWayPoint = "r"
			currentIndex = wayPointIndices[previousWayPoint]
		}
		toTravel := newIndex - currentIndex
		distanceTraveled += toTravel
		previousWayPoint = waypoint
		fmt.Print(waypoint)
	}
	fmt.Println()

	return distanceTraveled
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
