package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	lib "github.com/suroh1994/aoclib"
)

func TestImpl(t *testing.T) {
	tt := []struct {
		Input    string
		Expected int
	}{
		{
			Input:    "#...#\n.....\n.....\n.....\n#...#",
			Expected: 1,
		},
		{
			Input:    ".#..#\n.....\n.....\n.#..#\n.....",
			Expected: 1,
		},
		{
			Input:    ".....\n.....\n.##..\n.##..\n.....",
			Expected: 1,
		},
		{
			Input:    "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			Expected: 1,
		},
		{
			Input:    "#..#\n.##.\n.##.\n#..#",
			Expected: 2,
		},
		{
			Input:    "#...#\n.....\n..#.#\n.....\n#.#.#",
			Expected: 2,
		},
		{
			Input:    "#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#",
			Expected: 2,
		},
		{
			Input:    ".##..\n.##.#\n.....\n#.##.\n..##.",
			Expected: 2,
		},
		{
			Input:    "#.#.#\n.....\n#.#.#\n.....\n#.#.#",
			Expected: 5,
		},
		{
			Input:    "#####\n#####\n#####\n#####\n#####",
			Expected: 30,
		},
	}

	for i, tc := range tt {
		t.Run(fmt.Sprintf("Example #%d", i), func(t *testing.T) {
			input := lib.LinesToRuneMap(strings.Split(tc.Input, "\n"))
			received := countSquares(input)
			assert.Equal(t, tc.Expected, received)
		})
	}
}

func TestImplPart2(t *testing.T) {
	tt := []struct {
		Input    string
		Expected int
	}{
		{
			Input:    "#...#\n.....\n.....\n.....\n#...#",
			Expected: 1,
		},
		{
			Input:    ".#...\n....#\n.....\n#....\n...#.",
			Expected: 1,
		},
		{
			Input:    "..#..\n.....\n#...#\n.....\n..#..",
			Expected: 1,
		},
		{
			Input:    "....#..\n.......\n#......\n.......\n......#\n.......\n..#....",
			Expected: 1,
		},
		{
			Input:    "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
			Expected: 6,
		},
		{
			Input:    "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
			Expected: 6,
		},
		{
			Input:    "#.###\n.##.#\n##.##\n.#.#.\n.##.#",
			Expected: 5,
		},
		{
			Input:    "#######\n#######\n#######\n#######\n#######\n#######\n#######",
			Expected: 196,
		},
	}

	for i, tc := range tt {
		t.Run(fmt.Sprintf("Example #%d", i), func(t *testing.T) {
			input := lib.LinesToRuneMap(strings.Split(tc.Input, "\n"))
			received := countSquaresRotated(input)
			assert.Equal(t, tc.Expected, received)
		})
	}
}
