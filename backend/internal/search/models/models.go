package models

import (
	"strings"
	"unicode/utf8"
)

const (
	minQueryLength = 2
	maxQueryLength = 512
)

type Term string // normalised token

type Token string

// method to normalise the token.
// TODO: stemming/lemmitization
func (t *Token) Normalise() Term {
	return Term(strings.ToLower(string(*t)))
}

type Query string

func (q *Query) Validate() bool {
	s := string(*q)
	length := utf8.RuneCountInString(s)
	return length >= minQueryLength &&
		length <= maxQueryLength &&
		utf8.ValidString(s)
}
