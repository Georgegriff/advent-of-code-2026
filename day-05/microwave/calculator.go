package microwave

import (
	"aoc/utils"
	"fmt"
	"strconv"
)

func CalculateOutput(buttons []*Button, input string) int {
	outputAsString := input
	for _, button := range buttons {
		outputAsString = button.Press(outputAsString)
	}
	if outputAsString == "" {
		panic("nope!")
	}
	return utils.Atoi(outputAsString)
}

func SumDistinctReachable(buttons []*Button, startNumber, maxSize int) int {
	sum := 0

	perms := AllPermsWithRepeatUpTo(buttons, 3)

	startStr := strconv.Itoa(startNumber)
	seenNumbers := make(map[int]int)

	for i, perm := range perms {
		if i == 0 {
			fmt.Print(perm)
		}
		if fmt.Sprint(perm) == "[[9][9][9]]" {
			panic("hi")
		}
		output := CalculateOutput(perm, startStr)
		seenNumbers[output]++

	}
	for seen, _ := range seenNumbers {
		sum += seen
	}
	return sum
}
