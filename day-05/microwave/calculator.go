package microwave

import (
	"aoc/utils"
	"strconv"
)

func calculateOutput(buttons []*Button, input string, enforceMax bool) int {
	outputAsString := input
	for _, button := range buttons {
		if enforceMax {
			outputAsString = button.PressWithMax(outputAsString)

		} else {
			outputAsString = button.Press(outputAsString)
		}
	}
	if outputAsString == "" {
		panic("nope!")
	}
	return utils.Atoi(outputAsString)
}

func CalculateOutput(buttons []*Button, input string) int {
	return calculateOutput(buttons, input, false)
}

func CalculateOutputWithMax(buttons []*Button, input string) int {
	return calculateOutput(buttons, input, true)
}

func sumDistinctReachable(buttons []*Button, startNumber, maxSize int, enforceMax bool) int {
	if enforceMax {
		return sumReachableWithinMax(buttons, startNumber)
	}

	sum := 0
	perms := AllPermsWithRepeatUpTo(buttons, maxSize)
	startStr := strconv.Itoa(startNumber)
	seenNumbers := make(map[int]int)
	for _, perm := range perms {
		seenNumbers[CalculateOutput(perm, startStr)]++
	}
	for seen := range seenNumbers {
		sum += seen
	}
	return sum
}

func sumReachableWithinMax(buttons []*Button, startNumber int) int {
	seen := map[int]struct{}{startNumber: {}}
	queue := []int{startNumber}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentStr := strconv.Itoa(current)
		for _, button := range buttons {
			next := utils.Atoi(button.PressWithMax(currentStr))
			if _, ok := seen[next]; ok {
				continue
			}
			seen[next] = struct{}{}
			queue = append(queue, next)
		}
	}
	sum := 0
	for n := range seen {
		sum += n
	}
	return sum
}

func SumDistinctReachable(buttons []*Button, startNumber, maxSize int) int {
	return sumDistinctReachable(buttons, startNumber, maxSize, false)
}

func SumDistinctReachableWithMax(buttons []*Button, startNumber, maxSize int) int {
	return sumDistinctReachable(buttons, startNumber, maxSize, true)
}
