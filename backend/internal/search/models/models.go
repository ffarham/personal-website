package models

import "strings"

type Term string // normalised token

type Token string

// method to normalise the token.
// TODO: stemming/lemmitization
func (t *Token) Normalise() Term {
	return Term(strings.ToLower(string(*t)))
}

type Query string
