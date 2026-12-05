package utils

import "testing"

func CheckString(t *testing.T, got, want string) {
	if got != want {
		t.Errorf("got %s, wanted %s", got, want)
	}
}

func CheckInt(t *testing.T, got, want int) {
	if got != want {
		t.Errorf("got %d, wanted %d", got, want)
	}
}
