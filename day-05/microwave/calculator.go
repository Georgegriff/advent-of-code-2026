package microwave

import (
	"aoc/utils"
)

func CalculateOutput(buttons []*Button, input string) int {
	outputAsString := input
	for _, button := range buttons {
		outputAsString = button.Press(outputAsString)
	}

	return utils.Atoi(outputAsString)
}
