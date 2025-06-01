package utils

import (
	"math"
	"testing"
)

func TestCosineSimilarityPanic(t *testing.T) {
	tests := []struct {
		testName      string
		vector1       []float32
		vector2       []float32
		expectedError bool
	}{
		{
			"empty vectors",
			[]float32{},
			[]float32{},
			true,
		},
		{
			"vectors of different length",
			[]float32{.1},
			[]float32{.1, .2},
			true,
		},
		{
			"zero norm",
			[]float32{.1},
			[]float32{0},
			true,
		},
	}

	for _, test := range tests {
		defer func() {
			recover()
		}()
		CosineSimilarity(test.vector1, test.vector2)
		t.Error("expected consine similarity to panic")
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		testName           string
		vector1            []float32
		vector2            []float32
		expectedSimilarity float32
	}{
		{
			"same vectors",
			[]float32{.1, .2},
			[]float32{.1, .2},
			float32(1),
		},
		{
			"different vectors",
			[]float32{.1, .2},
			[]float32{.3, .4},
			float32(0.98387),
		},
		{
			"opposite vectors",
			[]float32{.1, .2},
			[]float32{-.1, -.2},
			float32(-1),
		},
	}

	for _, test := range tests {
		similarity := CosineSimilarity(test.vector1, test.vector2)

		if math.Abs(float64(similarity-test.expectedSimilarity)) > 0.0001 {
			t.Errorf(
				"expected consine similarity to be %f, but got %f",
				test.expectedSimilarity, similarity,
			)
			return
		}
	}
}
