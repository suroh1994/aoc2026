package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGeneratePassword(t *testing.T) {
	tt := []struct {
		settings []string
		expected string
	}{
		{
			settings: []string{
				"Seed: abcde",
				"Password start: 60",
				"Password length: 8",
			},
			expected: "dceacbed",
		},
		{
			settings: []string{
				"Seed: abcde",
				"Password start: 100000000000060",
				"Password length: 8",
			},
			expected: "edebcaac",
		},
	}

	for _, tc := range tt {
		t.Run(tc.expected, func(t *testing.T) {
			received := generatePassword(tc.settings)
			assert.Equal(t, tc.expected, received)
		})
	}
}
