package main

import (
	"aoc/readfile"
	"aoc/utils"
	"fmt"
	"log"
	"os"
	"slices"
	"time"
)

type Entry struct {
	ID    string
	Value int
}

func HasEntry(entries []Entry, id string) (bool, int) {
	for index, entry := range entries {
		if entry.ID == id {
			return true, index
		}
	}

	return false, -1
}

func AddEntry(entries []Entry, newEntry Entry) []Entry {
	isExisting, existingIndex := HasEntry(entries, newEntry.ID)
	if isExisting {
		entries[existingIndex].Value++
	} else {
		entries = append(entries, newEntry)
	}

	slices.SortFunc(entries, func(a, b Entry) int {
		return a.Value - b.Value
	})

	return entries
}

func MultiplyEntries(entries []Entry) int {
	sum := 0
	top_n := 3
	for index, entry := range entries {
		if index+1 > top_n {
			return sum
		}
		idAsNum := utils.Atoi(entry.ID)
		if sum == 0 {
			sum = idAsNum
		} else {
			sum = sum * idAsNum
		}
	}

	return sum
}

func Solve(path string) int {
	lines, err := readfile.Lines(path)
	if err != nil {
		log.Fatal(err)
	}

	var entries []Entry

	items := make(map[string]int)

	for _, line := range lines {
		fmt.Println(line)
		item, ok := items[line]
		if ok {
			items[line] = item + 1
		} else {
			items[line] = 1
		}
		updated_entry, ok := items[line]
		if !ok {
			log.Fatal("Missing in map")
		}
		entries = AddEntry(entries, Entry{
			ID:    line,
			Value: updated_entry,
		})

	}

	return MultiplyEntries(entries)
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
