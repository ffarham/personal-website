package indexes

import "math"

type Position uint8

func doesUniquePositionPropertyBreak(n int) bool {
	maxPosition := int(math.MaxUint8)
	return n > maxPosition
}
