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
	return b.press(currentDisplay)
}

func (b *Button) PressWithMax(currentDisplay string) string {
	newValue := b.press(currentDisplay)
	displayAsInt := utils.Atoi(newValue)
	if displayAsInt > 9999 {
		return currentDisplay
	}
	return newValue
}

func (b *Button) press(currentDisplay string) string {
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
	case OCT:
		//  integer divide by 8 until quotient is 0, answer is remainder digits reversed
		var remainders []string
		quotient := displayAsInt
		if quotient == 0 {
			return "0"
		}
		for quotient != 0 {
			remainder := quotient % 8
			quotient = quotient / 8
			remainders = append([]string{strconv.Itoa(remainder)}, remainders...)
		}
		remainderStr := strings.Join(remainders, "")
		if remainderStr == "0" {
			return "0"
		}
		return strings.TrimLeft(remainderStr, "0")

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

	return "0"
}

func CreateButtons(input string) []*Button {
	var buttons []*Button
	tokens := Tokenize(input)
	if len(tokens) == 0 {
		return buttons
	}
	currToken := tokens[0]
	for currToken != nil {
		button, endToken := parseButton(currToken)
		if button != nil {
			buttons = append(buttons, button)
		}
		currToken = endToken.nextToken
	}
	return buttons
}

func parseButton(currToken *Token) (*Button, *Token) {
	if currToken.Type != TOKEN_OPEN_BRACKET {
		log.Fatal("Invalid token")
	}
	nextToken := currToken.nextToken
	if nextToken == nil {
		log.Fatal("Invalid button")
	}
	switch nextToken.Type {
	case TOKEN_OCT:
		endBracket := nextToken.nextToken
		if nextToken.nextToken.Type != TOKEN_CLOSED_BRACKET {
			log.Fatal("Invalid oct button close")
		}
		return &Button{
			Type: OCT,
		}, endBracket
	case TOKEN_BKSP:
		endBracket := nextToken.nextToken
		if endBracket.Type != TOKEN_CLOSED_BRACKET {
			log.Fatal("Invalid bskp button close")
		}
		return &Button{
			Type: BKSP,
		}, endBracket
	case TOKEN_DIV, TOKEN_MULTI:
		numberToken := nextToken.nextToken
		if numberToken.Type != TOKEN_NUM {
			log.Fatal("Invalid division")

		}
		endBracket := numberToken.nextToken
		if endBracket.Type != TOKEN_CLOSED_BRACKET {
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
		}, endBracket

	case TOKEN_NUM:
		if nextToken.nextToken.Type == TOKEN_REPLACE {
			firstNumberToken := nextToken
			replaceToken := firstNumberToken.nextToken
			if replaceToken.nextToken.Type != TOKEN_NUM {
				log.Fatal("Invalid replace, must be number")
			}
			secondNumberToken := replaceToken.nextToken
			endBracket := secondNumberToken.nextToken
			if endBracket.Type != TOKEN_CLOSED_BRACKET {
				log.Fatal("Invalid close button on replace")
			}
			valueOne := utils.Atoi(firstNumberToken.Value)
			valueTwo := utils.Atoi(secondNumberToken.Value)
			return &Button{
				Type: REPLACE,
				Values: []int{
					valueOne, valueTwo,
				},
			}, endBracket
		} else if nextToken.nextToken.Type != TOKEN_CLOSED_BRACKET {
			log.Fatal("Invalid close button syntax")
		}
		endBracket := nextToken.nextToken
		value := utils.Atoi(nextToken.Value)
		return &Button{
			Type:   NUM,
			Values: []int{value},
		}, endBracket

	}
	log.Fatal("Invalid input")
	return nil, nil
}

func CreateButton(input string) *Button {
	buttons := CreateButtons(input)
	if len(buttons) > 0 {
		return buttons[0]
	}
	return nil
}
