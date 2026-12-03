package forest

import "testing"

func TestPrintGrid(t *testing.T) {
	grid := CreateGrid([]string{
		"#...#",
		".....",
		".....",
		".....",
		"#...#",
	})

	got := grid.PrintGrid()
	want := "\n#...#\n.....\n.....\n.....\n#...#"
	if got != want {
		t.Errorf("got %q, wanted %q", got, want)
	}
}
