package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/suroh1994/aoclib"
)

func TestSimpleDeduce(t *testing.T) {
	tt := []struct {
		input    [][]rune
		expected [][]rune
	}{
		{
			input: aoclib.LinesToRuneMap([]string{
				"...#..",
				"......",
				"F...F.",
				"L..7..",
				"......",
				"...#..",
			}),
			expected: aoclib.LinesToRuneMap([]string{
				"F-7#F7",
				"L.....",
				"F..JF.",
				"L..7..",
				"F.....",
				"L-J#LJ",
			}),
		},
		{
			input: aoclib.LinesToRuneMap([]string{
				"..........",
				".|.F..|...",
				"..|....-..",
				"...L.F-..J",
				"L...#...-.",
				".....-...|",
				"..7#L..|..",
				"|.........",
				"..||..-.-.",
				"..........",
			}),
			expected: aoclib.LinesToRuneMap([]string{
				"F7F-.....7",
				"|||F..|L..",
				"..||FJL-..",
				"...LJF-..J",
				"L..7#L..-7",
				"F..JF-.F7|",
				"|F7#L..|||",
				"|||F...JLJ",
				"||||..---7",
				"LJLJL----J",
			}),
		},
	}

	for _, tc := range tt {
		t.Run(string(tc.input[0]), func(t *testing.T) {
			received := simpleDeduce(tc.input)
			assert.Equal(t, runeMapToString(tc.expected), runeMapToString(received))
		})
	}
}

func TestCalculatePrintingTime(t *testing.T) {
	tt := []struct {
		input    [][]rune
		expected int
	}{
		{
			input: aoclib.LinesToRuneMap([]string{
				"F-7#F7",
				"L.....",
				"F..JF.",
				"L..7..",
				"F.....",
				"L-J#LJ",
			}),
			expected: 290521,
		},
		{
			input: aoclib.LinesToRuneMap([]string{
				"F-7",
				"|#|",
				"L-J",
			}),
			expected: 50104,
		},
		{
			input: aoclib.LinesToRuneMap([]string{
				"F7F-.....7",
				"|||F..|L..",
				"..||FJL-..",
				"...LJF-..J",
				"L..7#L..-7",
				"F..JF-.F7|",
				"|F7#L..|||",
				"|||F...JLJ",
				"||||..---7",
				"LJLJL----J",
			}),
			expected: 1853455,
		},
	}

	for _, tc := range tt {
		t.Run(fmt.Sprint(tc.input[0]), func(t *testing.T) {
			received := calculatePrintingTime(tc.input)
			assert.Equal(t, tc.expected, received)
		})
	}
}
