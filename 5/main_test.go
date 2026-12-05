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
			result := sumGeneratableNumbers(tc.input, 3)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestSumAllGeneratableNumbers(t *testing.T) {
	tt := []struct {
		input    string
		expected int
	}{
		{
			input:    "[9] [*9] [/2] [1->9] [oct] [bksp]",
			expected: 35332647,
		},
	}

	for _, tc := range tt {
		t.Run(tc.input, func(t *testing.T) {
			result := sumGeneratableNumbers(tc.input, -1)
			assert.Equal(t, tc.expected, result)
		})
	}
}
