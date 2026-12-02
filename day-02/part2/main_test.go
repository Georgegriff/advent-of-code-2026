package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/testp2.txt")
	want := 32
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample1(t *testing.T) {
	got := Solve("../inputs/testp21.txt")
	want := 33
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample2(t *testing.T) {
	got := Solve("../inputs/testp22.txt")
	want := 55
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample3(t *testing.T) {
	got := Solve("../inputs/testp23.txt")
	want := 103
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
