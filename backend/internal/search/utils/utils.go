package utils

import (
	"log"
	"math"
)

func CosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		log.Printf(
			"embedding dimensions %d and %d do not match when trying to calculate "+
				"cosine similarity", len(a), len(b),
		)
		return 0
	}
	var dotProduct, normA, normB float32

	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	normA = float32(math.Sqrt(float64(normA)))
	normB = float32(math.Sqrt(float64(normB)))

	if normA == 0 || normB == 0 {
		log.Printf("norm of embedding vector %v or %v is 0", a, b)
		return 0
	}

	return dotProduct / (normA * normB)
}
