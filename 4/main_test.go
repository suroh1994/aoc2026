package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindShortestPattern(t *testing.T) {
	tt := []struct {
		input    string
		expected int
	}{
		{input: "rgbrgbrgbr", expected: 3},
		{input: "?rv", expected: 2},
		{input: "o??v???y", expected: 5},
		{input: "??bg?v??", expected: 4},
		{input: "??b?????", expected: 1},
		{input: "???", expected: 1},
		{input: "v??ryr?r", expected: 6},
	}

	for _, tc := range tt {
		t.Run(tc.input, func(t *testing.T) {
			received := findShortestPattern(tc.input)
			assert.Equal(t, tc.expected, received)
		})
	}
}
