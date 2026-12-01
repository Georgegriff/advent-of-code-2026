package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/test.txt")
	want := 186276
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
