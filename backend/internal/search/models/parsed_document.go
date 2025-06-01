package models

import (
	"strings"

	"github.com/ffarham/personal-website/internal/models"
)

// normalised token.
type Term string

// some sequence of characters.
type Token string

// method to normalise the token.
// TODO: stemming/lemmitization
func (t *Token) Normalise() Term {
	return Term(strings.ToLower(string(*t)))
}

type ParsedDocument struct {
	models.DocID
	Terms []Term
}

type ParsedCollection []*ParsedDocument
