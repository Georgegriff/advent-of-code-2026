package location

import (
	"aoc/utils"
	"testing"
)

func TestParseCoordinateString(t *testing.T) {
	x1, y1 := parseCoordinateString("+0, -0")
	utils.CheckInt(t, x1, 0)
	utils.CheckInt(t, y1, 0)

	x2, y2 := parseCoordinateString("+17, -161")
	utils.CheckInt(t, x2, 17)
	utils.CheckInt(t, y2, -161)

	x3, y3 := parseCoordinateString("10606,13707")
	utils.CheckInt(t, x3, 10606)
	utils.CheckInt(t, y3, 13707)

}

func TestParseCoordinateType(t *testing.T) {
	location := ParseLocation("A is at 10606,13707")
	if location == nil {
		t.Error("Location was nil")
		return
	}
	utils.CheckString(t, location.ID, "A")
	utils.CheckInt(t, int(location.Kind.Kind()), int(COORDS))
	coords, ok := location.Kind.(Coordinates)
	utils.CheckBool(t, ok, true)
	utils.CheckInt(t, coords.x, 10606)
	utils.CheckInt(t, coords.y, 13707)
}

func TestParseOffsetType(t *testing.T) {
	location := ParseLocation("B is +17,-161 from A")
	if location == nil {
		t.Error("Location was nil")
		return
	}
	utils.CheckString(t, location.ID, "B")
	utils.CheckInt(t, int(location.Kind.Kind()), int(OFFSET))
	offset, ok := location.Kind.(Offset)
	utils.CheckBool(t, ok, true)
	utils.CheckInt(t, offset.XOffset, 17)
	utils.CheckInt(t, offset.YOffset, -161)
	utils.CheckString(t, offset.FromID, "A")
}

func TestParseBetweenType(t *testing.T) {
	location := ParseLocation("SHOVEL is between F and C")
	if location == nil {
		t.Error("Location was nil")
		return
	}
	utils.CheckString(t, location.ID, "SHOVEL")
	utils.CheckInt(t, int(location.Kind.Kind()), int(BETWEEN))
	between, ok := location.Kind.(Between)
	utils.CheckBool(t, ok, true)
	utils.CheckString(t, between.FromLabel, "F")
	utils.CheckString(t, between.ToLabel, "C")

}
