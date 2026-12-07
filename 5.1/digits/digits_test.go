package digits

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoundtrip(t *testing.T) {
	var values = []int{
		0,
		1,
		12,
		math.MaxInt,
	}

	for _, v := range values {
		assert.Equal(t, v, DigitsToInt(IntToDigits(v)))
	}
}
