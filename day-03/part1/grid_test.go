package main

import "testing"

func TestPrintGrid(t *testing.T) {
	byXY := map[int]map[int]*Tree{}
	for _, tree := range []*Tree{
		MakeTree(0, 0),
		MakeTree(4, 0),
		MakeTree(0, 4),
		MakeTree(4, 4),
	} {
		if byXY[tree.X] == nil {
			byXY[tree.X] = map[int]*Tree{}
		}
		byXY[tree.X][tree.Y] = tree
	}

	got := PrintGrid(byXY, 4, 4)
	want := "\n#...#\n.....\n.....\n.....\n#...#"
	if got != want {
		t.Errorf("got %q, wanted %q", got, want)
	}
}
