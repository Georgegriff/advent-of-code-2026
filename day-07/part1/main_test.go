package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/test.txt")
	want := "SHOVEL is at 10185,13797"
	if got != want {
		t.Errorf("got %s, wanted %s", got, want)
	}
}
