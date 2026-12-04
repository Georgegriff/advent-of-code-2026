package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/test-part2.txt")
	want := 16
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
