package main

import (
	"strings"
	"unicode"
)

func Split(code string) []string {
	var tokens []string
	var current strings.Builder

	singleCharTokens := map[rune]bool{
		'=': true,
		'+': true,
		'-': true,
		'*': true,
		'/': true,
		'(': true,
		')': true,
		';': true,
	}

	for _, ch := range code {
		if unicode.IsSpace(ch) {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		} else if singleCharTokens[ch] {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
			tokens = append(tokens, string(ch))
		} else {
			current.WriteRune(ch)
		}
	}

	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}

	return tokens
}