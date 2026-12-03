package forest

import (
	"testing"
)

func MakeTreees() (t1, t2, t3, t4 *Tree) {
	return MakeTree(0, 0), MakeTree(5, 0), MakeTree(5, 5), MakeTree(0, 5)
}

func MakeTreees2() (t1, t2, t3, t4 *Tree) {
	return MakeTree(0, 0), MakeTree(3, 0), MakeTree(3, 3), MakeTree(0, 3)
}

func TestAddSquare(t *testing.T) {
	t1, t2, t3, t4 := MakeTreees()
	store := CreateSquareStore()
	square1 := ConstructSquare(t1, t2, t3, t4)
	store.Add(square1)
	square2 := ConstructSquare(t1, t2, t3, t4)
	store.Add(square2)
	got := store.Count()
	want := 1
	if got != want {
		t.Errorf("got '%d', wanted '%d'", got, want)
	}
}

func TestAddSquare2(t *testing.T) {
	t1, t2, t3, t4 := MakeTreees()
	t5, t6, t7, t8 := MakeTreees2()
	store := CreateSquareStore()
	square1 := ConstructSquare(t1, t2, t3, t4)
	store.Add(square1)
	square2 := ConstructSquare(t5, t6, t7, t8)
	store.Add(square2)
	got := store.Count()
	want := 2
	if got != want {
		t.Errorf("got '%d', wanted '%d'", got, want)
	}
}
