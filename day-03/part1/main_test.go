package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/test.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample2(t *testing.T) {
	got := Solve("../inputs/test2.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample3(t *testing.T) {
	got := Solve("../inputs/test3.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample4(t *testing.T) {
	got := Solve("../inputs/test4.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample5(t *testing.T) {
	got := Solve("../inputs/test5.txt")
	want := 2
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample6(t *testing.T) {
	got := Solve("../inputs/test6.txt")
	want := 2
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample7(t *testing.T) {
	got := Solve("../inputs/test7.txt")
	want := 2
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample8(t *testing.T) {
	got := Solve("../inputs/test8.txt")
	want := 2
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample9(t *testing.T) {
	got := Solve("../inputs/test9.txt")
	want := 5
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample30(t *testing.T) {
	got := Solve("../inputs/test10.txt")
	want := 30
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
