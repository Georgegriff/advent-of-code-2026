package password

import (
	"log"
	"strconv"
	"strings"
)

type PasswordGenerator struct {
	Seed   string
	Start  int
	Length int
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func (p *PasswordGenerator) Generate() string {
	requiredIndexEnd := p.Start + p.Length
	inputStr := p.Seed
	step := 1
	for requiredIndexEnd >= len(inputStr)-1 {
		// take index steps -1 + N
		subString := p.grabStepSubstring(inputStr, step)
		inputStr = inputStr + reverseString(subString)
		step++
	}

	return p.grabPasswordAt(inputStr)
}

func (p *PasswordGenerator) grabPasswordAt(input string) string {
	passwordEndIndex := p.Start + p.Length
	lastIndex := len(input) - 1
	if p.Start <= lastIndex && (passwordEndIndex <= lastIndex) {

		return input[p.Start:passwordEndIndex]
	}
	log.Fatal("Step out of bounds")
	return ""
}

func (p *PasswordGenerator) grabStepSubstring(input string, step int) string {
	startStepIndex := step - 1
	lastIndex := len(input) - 1
	passwordEndIndex := startStepIndex + step
	if startStepIndex <= lastIndex && (passwordEndIndex <= lastIndex) {

		return input[startStepIndex:passwordEndIndex]
	}
	log.Fatal("Step out of bounds")
	return ""
}

func ParseGenerator(lines []string) *PasswordGenerator {
	if len(lines) != 3 {
		log.Fatal("Invalid generator input")
	}
	seedStr := strings.Split(lines[0], "Seed: ")
	passwordStartStr := strings.Split(lines[1], "Password start: ")
	passwordLenStr := strings.Split(lines[2], "Password length: ")

	passwordStart, err := strconv.Atoi(passwordStartStr[1])
	if err != nil {
		log.Fatal(err)
	}
	passwordLength, err := strconv.Atoi(passwordLenStr[1])
	if err != nil {
		log.Fatal(err)
	}

	return &PasswordGenerator{
		Seed:   seedStr[1],
		Start:  passwordStart - 1,
		Length: passwordLength,
	}
}
