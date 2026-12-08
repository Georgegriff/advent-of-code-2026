package password

import (
	"aoc/utils"
	"testing"
)

func TestParseGeneratorLines(t *testing.T) {

	generator := ParseGenerator([]string{"Seed: abcde", "Password start: 60", "Password length: 8"})
	utils.CheckString(t, generator.Seed, "abcde")
	utils.CheckInt(t, generator.Length, 8)
	utils.CheckInt(t, generator.Start, 59)
}

func TestGrabSubstring(t *testing.T) {
	generator := ParseGenerator([]string{"Seed: abcde", "Password start: 60", "Password length: 8"})
	utils.CheckString(t, generator.grabStepSubstring(generator.Seed, 1), "a")
	utils.CheckString(t, generator.grabStepSubstring("abcdea", 2), "bc")
	utils.CheckString(t, generator.grabStepSubstring("abcdeacb", 3), "cde")

}

func TestGeneratePassword(t *testing.T) {
	generator := ParseGenerator([]string{"Seed: abcde", "Password start: 60", "Password length: 8"})
	utils.CheckString(t, generator.Generate(), "dceacbed")
}
