package models

import "testing"

func TestNormaliseToken(t *testing.T) {
	tests := []struct {
		testName     string
		token        Token
		expectedTerm Term
	}{
		{
			testName:     "normalised token",
			token:        Token("test"),
			expectedTerm: Term("test"),
		},
		{
			testName:     "unnormalised token",
			token:        Token("TEST"),
			expectedTerm: Term("test"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			term := tt.token.Normalise()
			if term != tt.expectedTerm {
				t.Errorf(
					"expected normalised token to be %s, but got %s",
					tt.expectedTerm, tt.token,
				)
			}
		})
	}
}
