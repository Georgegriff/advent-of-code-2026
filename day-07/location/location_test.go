package location

import (
	"aoc/utils"
	"testing"
)

func TestPrintLocationCoordinate(t *testing.T) {
	location := Location{
		ID: "A",
		Kind: Coordinates{
			X: 10606,
			Y: 13707,
		},
	}
	utils.CheckString(t, location.String(), "A is at 10606,13707")
}

func TestPrintLocationOffset(t *testing.T) {
	location := Location{
		ID: "B",
		Kind: Offset{
			FromID:  "A",
			XOffset: +17,
			YOffset: -161,
		},
	}
	utils.CheckString(t, location.String(), "B is +17,-161 from A")
}

func TestPrintLocationBetween(t *testing.T) {
	location := Location{
		ID: "SHOVEL",
		Kind: Between{
			FromID: "F",
			ToID:   "C",
		},
	}
	utils.CheckString(t, location.String(), "SHOVEL is between F and C")
}
