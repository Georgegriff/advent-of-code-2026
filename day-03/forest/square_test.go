package forest

import (
	"fmt"
	"testing"
)

func MakeTrees() (t1, t2, t3, t4 *Tree) {
	return MakeTree(0, 0), MakeTree(5, 0), MakeTree(5, 5), MakeTree(0, 5)
}

func TestPrintSquare(t *testing.T) {
	t1, t2, t3, t4 := MakeTrees()
	square := ConstructSquare(t1, t2, t3, t4)
	got := fmt.Sprint(square)
	want := "[0,0],[5,0],[5,5],[0,5]"
	if got != want {
		t.Errorf("got '%s', wanted '%s'", got, want)
	}
}

func TestPrintSquareOrder1(t *testing.T) {
	t1, t2, t3, t4 := MakeTrees()
	square := ConstructSquare(t2, t1, t3, t4)
	got := fmt.Sprint(square)
	want := "[0,0],[5,0],[5,5],[0,5]"
	if got != want {
		t.Errorf("got '%s', wanted '%s'", got, want)
	}
}

func TestPrintSquareOrder2(t *testing.T) {
	t1, t2, t3, t4 := MakeTrees()
	square := ConstructSquare(t4, t3, t2, t1)
	got := fmt.Sprint(square)
	want := "[0,0],[5,0],[5,5],[0,5]"
	if got != want {
		t.Errorf("got '%s', wanted %s", got, want)
	}
}

func TestPrintSquareOrder3(t *testing.T) {
	t1, t2, t3, t4 := MakeTrees()
	square := ConstructSquare(t3, t1, t4, t2)
	got := fmt.Sprint(square)
	want := "[0,0],[5,0],[5,5],[0,5]"
	if got != want {
		t.Errorf("got '%s', wanted '%s'", got, want)
	}
}
