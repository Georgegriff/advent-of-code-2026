package location

import (
	"aoc/utils"
	"testing"
)

func TestLocateCoordinate(t *testing.T) {
	store := CreateLocator()
	store.AddLocation(ParseLocation("A is at 10606,13707"))
	coords, _ := store.Locate("A")
	utils.CheckInt(t, coords.X, 10606)
	utils.CheckInt(t, coords.Y, 13707)
}

func TestLocateOffset(t *testing.T) {
	store := CreateLocator()
	store.AddLocation(ParseLocation("A is at 10606,13707"))
	store.AddLocation(ParseLocation("B is +17,-161 from A"))

	coords, _ := store.Locate("B")
	utils.CheckInt(t, coords.X, 10623)
	utils.CheckInt(t, coords.Y, 13546)
}

func TestLocateBetween(t *testing.T) {
	store := CreateLocator()
	store.AddLocation(ParseLocation("A is at 10606,13707"))
	store.AddLocation(ParseLocation("B is +17,-161 from A"))
	store.AddLocation(ParseLocation("E is at 10379,13888"))
	store.AddLocation(ParseLocation("D is between E and B"))

	coords, _ := store.Locate("D")
	utils.CheckInt(t, coords.X, 10501)
	utils.CheckInt(t, coords.Y, 13717)
}
