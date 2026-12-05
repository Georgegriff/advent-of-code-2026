package microwave

import (
	"testing"

	"aoc/utils"
)

func TestPermLength(t *testing.T) {

	buttons := CreateButtons("[9] [*9] [/2] [1->9] [oct] [bksp]")
	utils.CheckInt(t, len(buttons), 6)
	permutations := AllPermsWithRepeatUpTo(buttons, 3)
	utils.CheckInt(t, len(permutations), 258)

}
