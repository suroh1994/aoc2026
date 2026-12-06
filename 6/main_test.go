package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindMostCentralID(t *testing.T) {
	tt := []struct {
		input    []string
		expected int
	}{
		{
			input: []string{
				"7-8",
				"6-9,8",
				"1-4,6",
				"5-7,6,2",
				"9-2,4",
				"3-1",
				"8-3",
			},
			expected: 6,
		},
	}
	for _, tc := range tt {
		t.Run(tc.input[0], func(t *testing.T) {
			received := findMostCentralID(tc.input)
			assert.Equal(t, tc.expected, received)
		})
	}
}
