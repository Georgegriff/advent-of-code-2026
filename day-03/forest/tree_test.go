package forest

import (
	"fmt"
	"testing"
)

func TestPrintCoordinate(t *testing.T) {

	tree := Tree{
		X: 1,
		Y: 2,
	}
	got := fmt.Sprint(tree)
	want := "[1,2]"
	if got != want {
		t.Errorf("got %s, wanted %s", got, want)
	}
}
