package models

import "github.com/ffarham/personal-website/internal/models"

type ParsedDocument struct {
	models.DocID
	Terms []Term
}

type ParsedCollection []*ParsedDocument
