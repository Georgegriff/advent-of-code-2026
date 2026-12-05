package microwave

import (
	"regexp"
	"strings"
)

type TokenType int

const (
	TOKEN_OPEN_BRACKET TokenType = iota
	TOKEN_NUM
	TOKEN_DIV
	TOKEN_MULTI
	TOKEN_REPLACE
	TOKEN_CLOSED_BRACKET
	TOKEN_OCT
	TOKEN_BKSP
)

type Token struct {
	Type      TokenType
	Value     string
	nextToken *Token
}

func Tokenize(input string) []*Token {
	chars := strings.Split(input, "")
	position := 0

	var tokens []*Token
	tokens = nextToken(chars, position, tokens)

	return tokens
}

func nextToken(chars []string, position int, tokens []*Token) []*Token {
	max := len(chars)
	if position >= max {
		return tokens
	}
	currentChar := chars[position]
	var prevToken *Token
	if len(tokens) > 0 {
		prevToken = tokens[len(tokens)-1]
	}
	var newToken *Token
	switch currentChar {
	case "[":
		newToken = &Token{
			Type: TOKEN_OPEN_BRACKET,
		}

	case "]":
		newToken = &Token{
			Type: TOKEN_CLOSED_BRACKET,
		}
	case "-":
		peek := position + 1
		if peek <= max && chars[peek] == ">" {
			position = position + 1
			newToken = &Token{
				Type: TOKEN_REPLACE,
			}
		}
	case "*":
		newToken = &Token{
			Type: TOKEN_MULTI,
		}
	case "/":
		newToken = &Token{
			Type: TOKEN_DIV,
		}
	case "o":
		peekC := position + 1
		peekT := peekC + 1
		if chars[peekC] == "c" && chars[peekT] == "t" {
			position = peekT
			newToken = &Token{
				Type: TOKEN_OCT,
			}
		}

	case "b":
		peekK := position + 1
		peekS := peekK + 1
		peekP := peekS + 1
		if chars[peekK] == "k" && chars[peekS] == "s" && chars[peekP] == "p" {
			position = peekP
			newToken = &Token{
				Type: TOKEN_BKSP,
			}
		}

	}
	if newToken == nil {
		isNumber := regexp.MustCompile(`^\d+$`).MatchString
		numStr := currentChar
		if isNumber(numStr) {
			peek := position + 1
			peekChar := chars[peek]
			for isNumber(peekChar) == true {
				numStr = numStr + peekChar
				peek += 1
				peekChar = chars[peek]
			}
			position = peek - 1
			newToken = &Token{
				Type:  TOKEN_NUM,
				Value: numStr,
			}
		}
	}
	if prevToken != nil {
		prevToken.nextToken = newToken
	}
	if newToken != nil {
		tokens = append(tokens, newToken)
	}
	return nextToken(chars, position+1, tokens)
}
