package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSumGeneratableNumbers(t *testing.T) {
	tt := []struct {
		input    string
		expected int
	}{
		{
			input:    "[9] [*9] [/2] [1->9] [oct] [bksp]",
			expected: 4268,
		},
	}

	for _, tc := range tt {
		t.Run(tc.input, func(t *testing.T) {
			result := sumGeneratableNumbers(tc.input)
			assert.Equal(t, tc.expected, result)
		})
	}
}
