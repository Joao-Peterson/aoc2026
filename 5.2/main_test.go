package main

import (
	"app/digits"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRoundtrip(t *testing.T) {
	values := map[int][]Command{
		0:    []Command{Command{op: CommandSet, value1: 0}, Command{op: CommandSet, value1: 1}, Command{op: CommandBksp}},
		10:   []Command{Command{op: CommandSet, value1: 8}, Command{op: CommandOct}},
		50:   []Command{Command{op: CommandSet, value1: 2}, Command{op: CommandSet, value1: 5}, Command{op: CommandMul, value1: 2}},
		25:   []Command{Command{op: CommandSet, value1: 5}, Command{op: CommandSet, value1: 0}, Command{op: CommandDiv, value1: 2}},
		5:    []Command{Command{op: CommandSet, value1: 1}, Command{op: CommandSet, value1: 1}, Command{op: CommandDiv, value1: 2}},
		1101: []Command{Command{op: CommandSet, value1: 1}, Command{op: CommandSet, value1: 2}, Command{op: CommandSet, value1: 0}, Command{op: CommandSet, value1: 2}, Command{op: CommandSwap, value1: 2, value2: 1}},
	}

	for expected, commands := range values {
		res := []int{}
		for _, cmd := range commands {
			res = applyCommand(res, cmd)
		}
		resVal := digits.DigitsToInt(res)
		assert.Equal(t, expected, resVal)
	}
}
