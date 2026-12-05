package microwave

import "testing"

func TestCalculateOutputEmpty(t *testing.T) {
	buttons := CreateButtons("")
	checkInt(t, CalculateOutput(buttons, "0"), 0)
}

func TestCalculateOutputs(t *testing.T) {
	checkInt(t, CalculateOutput(CreateButtons("[9][oct][bksp]"), "0"), 1)
	checkInt(t, CalculateOutput(CreateButtons("[9][/2][/2]"), "0"), 2)
	checkInt(t, CalculateOutput(CreateButtons("[9][/2]"), "0"), 4)
	checkInt(t, CalculateOutput(CreateButtons("[9][oct][/2]"), "0"), 5)
	checkInt(t, CalculateOutput(CreateButtons("[9][*9][bksp]"), "0"), 8)
	checkInt(t, CalculateOutput(CreateButtons("[9]"), "0"), 9)
	checkInt(t, CalculateOutput(CreateButtons("[9][oct]"), "0"), 11)
	checkInt(t, CalculateOutput(CreateButtons("[9][oct][oct]"), "0"), 13)
	checkInt(t, CalculateOutput(CreateButtons("[9][/2][*9]"), "0"), 36)
	checkInt(t, CalculateOutput(CreateButtons("[9][*9][/2]"), "0"), 40)
	checkInt(t, CalculateOutput(CreateButtons("[9][9][/2]"), "0"), 49)
	checkInt(t, CalculateOutput(CreateButtons("[9][*9]"), "0"), 81)
	checkInt(t, CalculateOutput(CreateButtons("[9][*9][1->9]"), "0"), 89)
	checkInt(t, CalculateOutput(CreateButtons("[9][9]"), "0"), 99)
	checkInt(t, CalculateOutput(CreateButtons("[9][oct][9]"), "0"), 119)
	checkInt(t, CalculateOutput(CreateButtons("[9][*9][oct]"), "0"), 121)
	checkInt(t, CalculateOutput(CreateButtons("[9][9][oct]"), "0"), 143)
	checkInt(t, CalculateOutput(CreateButtons("[9][*9][*9]"), "0"), 729)
	checkInt(t, CalculateOutput(CreateButtons("[9][*9][9]"), "0"), 819)
	checkInt(t, CalculateOutput(CreateButtons("[9][9][*9]"), "0"), 891)
	checkInt(t, CalculateOutput(CreateButtons("[9][9][9]"), "0"), 999)
}
