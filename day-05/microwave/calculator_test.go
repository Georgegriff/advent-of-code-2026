package microwave

import "testing"

func TestCalculateOutputEmpty(t *testing.T) {
	buttons := CreateButtons("")
	checkInt(t, CalculateOutput(buttons, "0"), 0)
}

// func TestCalculateOutputs(t *testing.T) {
// 	buttons := CreateButtons("[9][oct][bksp]")
// 	checkInt(t, CalculateOutput(buttons, "0"), 0)
// }
