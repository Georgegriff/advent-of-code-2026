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

func CheckBool(t *testing.T, got, want bool) {
	if got != want {
		t.Errorf("got %t, wanted %t", got, want)
	}
}
