package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/test.txt")
	want := 16
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample1(t *testing.T) {
	got := Solve("../inputs/test1.txt")
	want := 11
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample2(t *testing.T) {
	got := Solve("../inputs/test2.txt")
	want := 30
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample3(t *testing.T) {
	got := Solve("../inputs/test3.txt")
	want := 35
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
