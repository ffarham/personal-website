package utils

import (
	"math"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		testName           string
		vector1            []float32
		vector2            []float32
		expectedSimilarity float32
	}{
		{
			"empty vectors",
			[]float32{},
			[]float32{},
			0,
		},
		{
			"vectors of different length",
			[]float32{.1},
			[]float32{.1, .2},
			0,
		},
		{
			"zero norm",
			[]float32{.1},
			[]float32{0},
			0,
		},
		{
			"same vectors",
			[]float32{.1, .2},
			[]float32{.1, .2},
			1,
		},
		{
			"different vectors",
			[]float32{.1, .2},
			[]float32{.3, .4},
			0.98387,
		},
		{
			"opposite vectors",
			[]float32{.1, .2},
			[]float32{-.1, -.2},
			-1,
		},
	}

	for _, test := range tests {
		similarity := CosineSimilarity(test.vector1, test.vector2)

		if math.Abs(float64(similarity-test.expectedSimilarity)) > 0.0001 {
			t.Errorf(
				"expected consine similarity to be %f, got %f",
				test.expectedSimilarity, similarity,
			)
			return
		}
	}
}
