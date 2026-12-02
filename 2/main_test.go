package main

import (
	"fmt"
	"testing"
)

func TestDistanceTravelled(t *testing.T) {
	tt := []struct {
		input  string
		output int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tc := range tt {
		t.Run(tc.input, func(t *testing.T) {
			received := distanceTravelled(tc.input)
			if received != tc.output {
				fmt.Printf("Expected %d, got %d\n", tc.output, received)
				t.Fail()
			}
		})
	}
}

func TestMaxDistanceTravelled(t *testing.T) {
	tt := []struct {
		input  string
		output int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tc := range tt {
		t.Run(tc.input, func(t *testing.T) {
			received := distanceTravelled(amplifyProgram(tc.input))
			if received != tc.output {
				fmt.Printf("Expected %d, got %d\n", tc.output, received)
				t.Fail()
			}
		})
	}
}
