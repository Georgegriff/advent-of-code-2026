package main

import "testing"

func TestSample(t *testing.T) {
	got := Solve("../inputs/part2-test1.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample2(t *testing.T) {
	got := Solve("../inputs/part2-test2.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample3(t *testing.T) {
	got := Solve("../inputs/part2-test3.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample4(t *testing.T) {
	got := Solve("../inputs/part2-test4.txt")
	want := 1
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample5(t *testing.T) {
	got := Solve("../inputs/part2-test5.txt")
	want := 6
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample6(t *testing.T) {
	got := Solve("../inputs/part2-test6.txt")
	want := 6
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample7(t *testing.T) {
	got := Solve("../inputs/part2-test7.txt")
	want := 5
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}

func TestSample8(t *testing.T) {
	got := Solve("../inputs/part2-test8.txt")
	want := 196
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
