package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/test.txt")
	want := "dceacbed"
	if got != want {
		t.Errorf("got %s, wanted %s", got, want)
	}
}
