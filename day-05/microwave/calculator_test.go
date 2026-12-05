package microwave

import (
	"testing"

	"aoc/utils"
)

func TestCalculateOutputEmpty(t *testing.T) {
	buttons := CreateButtons("")
	utils.CheckInt(t, CalculateOutput(buttons, "0"), 0)
}

func TestCalculateOutputs(t *testing.T) {
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][oct][bksp]"), "0"), 1)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][/2][/2]"), "0"), 2)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][/2]"), "0"), 4)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][oct][/2]"), "0"), 5)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][*9][bksp]"), "0"), 8)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9]"), "0"), 9)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][oct]"), "0"), 11)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][oct][oct]"), "0"), 13)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][/2][*9]"), "0"), 36)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][*9][/2]"), "0"), 40)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][9][/2]"), "0"), 49)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][*9]"), "0"), 81)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][*9][1->9]"), "0"), 89)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][9]"), "0"), 99)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][oct][9]"), "0"), 119)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][*9][oct]"), "0"), 121)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][9][oct]"), "0"), 143)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][*9][*9]"), "0"), 729)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][*9][9]"), "0"), 819)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][9][*9]"), "0"), 891)
	utils.CheckInt(t, CalculateOutput(CreateButtons("[9][9][9]"), "0"), 999)
}

func TestSumDistinct(t *testing.T) {
	buttons := CreateButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	utils.CheckInt(t, SumDistinctReachable(buttons, 0, 3), 4268)
}

func TestSumDistinctEvery(t *testing.T) {
	buttons := CreateButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	utils.CheckInt(t, SumDistinctReachableWithMax(buttons, 0, len(buttons)), 35332647)
}
