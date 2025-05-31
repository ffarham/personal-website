package models

import "testing"

func TestNormaliseToken(t *testing.T) {
	tests := []struct {
		testName              string
		token                 Token
		expectedNormalisation Token
	}{
		{
			testName:              "normalised token",
			token:                 Token("test"),
			expectedNormalisation: Token("test"),
		},
		{
			testName:              "unnormalised token",
			token:                 Token("TEST"),
			expectedNormalisation: Token("test"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			tt.token.Normalise()
			if tt.token != tt.expectedNormalisation {
				t.Errorf(
					"expected normalised token to be %s, but got %s",
					tt.expectedNormalisation, tt.token,
				)
			}
		})
	}
}
