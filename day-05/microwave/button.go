package microwave

import (
	"aoc/utils"
	"fmt"
	"log"
	"strconv"
	"strings"
)

type ButtonType int

// Define directions using iota
const (
	NUM ButtonType = iota
	MULT
	DIV
	REPLACE
	OCT
	BKSP
)

func (t ButtonType) String() string {
	switch t {
	case NUM:
		return "[A]"
	case MULT:
		return "[*A]"
	case DIV:
		return "[/A]"
	case REPLACE:
		return "[A->B]"
	case OCT:
		return "[oct]"
	case BKSP:
		return "[bksp]"
	default:
		return "[INVALID]"
	}
}

type Button struct {
	Type   ButtonType
	Values []int
}

func (b *Button) valueAsString(valueIndex int) string {
	return fmt.Sprintf("%d", b.Values[valueIndex])
}

func (b *Button) String() string {
	startRune := 'A'
	stringValue := fmt.Sprint(b.Type)
	for i := 0; i < len(b.Values); i++ {
		nextChar := startRune + rune(i)
		stringValue = strings.Replace(stringValue, string(nextChar), b.valueAsString(i), 1)
	}
	return stringValue
}

func (b *Button) Press(currentDisplay string) string {
	displayAsInt := utils.Atoi(currentDisplay)
	switch b.Type {
	case NUM:
		if displayAsInt == 0 {
			return b.valueAsString(0)
		} else {
			return currentDisplay + b.valueAsString(0)
		}
	case MULT:
		value := b.Values[0]
		return strconv.Itoa(displayAsInt * value)
	case DIV:
		value := b.Values[0]
		return strconv.Itoa(displayAsInt / value)
	case REPLACE:
		prevValue := strconv.Itoa(b.Values[0])
		toValue := strconv.Itoa(b.Values[1])
		return strings.ReplaceAll(currentDisplay, prevValue, toValue)
	case BKSP:
		if len(currentDisplay) == 1 {
			return "0"
		}
		runes := []rune(currentDisplay)
		if len(runes) == 0 {
			return "0"
		}
		return string(runes[:len(runes)-1])
	}

	return ""
}

func parseButton(input string) *Button {
	tokens := Tokenize(input)
	if len(tokens) == 0 {
		log.Fatal("Could not parse button")
	}
	firstToken := tokens[0]
	if firstToken.Type != TOKEN_OPEN_BRACKET {
		log.Fatal("Invalid token")
	}
	nextToken := firstToken.nextToken
	if nextToken == nil {
		log.Fatal("Invalid button")
	}
	switch nextToken.Type {
	case TOKEN_OCT:
		if nextToken.nextToken.Type != TOKEN_CLOSED_BRACKET {
			log.Fatal("Invalid oct button close")
		}
		return &Button{
			Type: OCT,
		}
	case TOKEN_BKSP:
		if nextToken.nextToken.Type != TOKEN_CLOSED_BRACKET {
			log.Fatal("Invalid bskp button close")
		}
		return &Button{
			Type: BKSP,
		}
	case TOKEN_DIV, TOKEN_MULTI:
		numberToken := nextToken.nextToken
		if numberToken.Type != TOKEN_NUM {
			log.Fatal("Invalid division")

		}
		if numberToken.nextToken.Type != TOKEN_CLOSED_BRACKET {
			log.Fatal("Invalid close button syntax")
		}
		value := utils.Atoi(numberToken.Value)
		var opType ButtonType
		if nextToken.Type == TOKEN_DIV {
			opType = DIV
		} else {
			opType = MULT
		}
		return &Button{
			Type:   opType,
			Values: []int{value},
		}

	case TOKEN_NUM:
		if nextToken.nextToken.Type == TOKEN_REPLACE {
			firstNumberToken := nextToken
			replaceToken := firstNumberToken.nextToken
			if replaceToken.nextToken.Type != TOKEN_NUM {
				log.Fatal("Invalid replace, must be number")
			}
			secondNumberToken := replaceToken.nextToken
			if secondNumberToken.nextToken.Type != TOKEN_CLOSED_BRACKET {
				log.Fatal("Invalid close button on replace")
			}
			valueOne := utils.Atoi(firstNumberToken.Value)
			valueTwo := utils.Atoi(secondNumberToken.Value)
			return &Button{
				Type: REPLACE,
				Values: []int{
					valueOne, valueTwo,
				},
			}
		} else if nextToken.nextToken.Type != TOKEN_CLOSED_BRACKET {
			log.Fatal("Invalid close button syntax")
		}
		value := utils.Atoi(nextToken.Value)
		return &Button{
			Type:   NUM,
			Values: []int{value},
		}

	}
	log.Fatal("Invalid input")
	return nil
}

func CreateButton(input string) *Button {
	return parseButton(input)
}
