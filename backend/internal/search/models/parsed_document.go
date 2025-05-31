package models

import (
	"strings"

	"github.com/ffarham/personal-website/internal/models"
)

type Token string

// method to normalise the token.
// TODO: stemming/lemmitization
func (t *Token) Normalise() {
	*t = Token(strings.ToLower(string(*t)))
}

type ParsedDocument struct {
	models.DocID
	Tokens []Token
}
