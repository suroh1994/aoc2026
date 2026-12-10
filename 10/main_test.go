package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/suroh1994/aoclib"
)

func TestSplitInputIntoRegions(t *testing.T) {
	tt := []struct {
		input    []string
		expected [][]string
	}{
		{
			input: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
				"",
				"#########################",
				"#@..#.#@....#@..#.#@....#",
				"#.###.#.#####.#.#.#####.#",
				"#.....#.#...#.#.#.#.#...#",
				"#####.#.#.###.###.#.#.###",
				"#....S#....S#....S#....S#",
				"#########################",
				"",
				"#########################",
				"#@..#...#@....#.#@......#",
				"#.#.#.#.#.#####.#.#.#####",
				"#.#...#.#.#.....#.#.....#",
				"#.#######.#.###.#.#####.#",
				"#...#...#.#...#.#.#...#.#",
				"#.#.#.###.###.#.#.###.#.#",
				"#.#....S#.....#S#...#..S#",
				"#########################",
			},
			expected: [][]string{
				{
					"###################",
					"#@#...#@....#@....#",
					"#.#.#.#.###.#.#####",
					"#...#.#.#.#.#.#...#",
					"#.#####.#.#.#.#.#.#",
					"#....S#...#S#...#S#",
					"###################",
				},
				{
					"#########################",
					"#@..#.#@....#@..#.#@....#",
					"#.###.#.#####.#.#.#####.#",
					"#.....#.#...#.#.#.#.#...#",
					"#####.#.#.###.###.#.#.###",
					"#....S#....S#....S#....S#",
					"#########################",
				},
				{
					"#########################",
					"#@..#...#@....#.#@......#",
					"#.#.#.#.#.#####.#.#.#####",
					"#.#...#.#.#.....#.#.....#",
					"#.#######.#.###.#.#####.#",
					"#...#...#.#...#.#.#...#.#",
					"#.#.#.###.###.#.#.###.#.#",
					"#.#....S#.....#S#...#..S#",
					"#########################",
				},
			},
		},
	}

	for _, tc := range tt {
		t.Run("example", func(t *testing.T) {
			received := splitInputIntoRegions(tc.input)
			assert.Equal(t, tc.expected, received)
		})
	}
}

func TestFindRobotsAndSheltersInRegion(t *testing.T) {
	tt := []struct {
		input            []string
		expectedRobots   []aoclib.Point2D
		expectedShelters []aoclib.Point2D
	}{
		{
			input: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
			},
			expectedRobots: []aoclib.Point2D{
				{X: 1, Y: 1},
				{X: 1, Y: 7},
				{X: 1, Y: 13},
			},
			expectedShelters: []aoclib.Point2D{
				{X: 5, Y: 5},
				{X: 5, Y: 11},
				{X: 5, Y: 17},
			},
		},
		{
			input: []string{
				"#########################",
				"#@..#.#@....#@..#.#@....#",
				"#.###.#.#####.#.#.#####.#",
				"#.....#.#...#.#.#.#.#...#",
				"#####.#.#.###.###.#.#.###",
				"#....S#....S#....S#....S#",
				"#########################",
			},
			expectedRobots: []aoclib.Point2D{
				{X: 1, Y: 1},
				{X: 1, Y: 7},
				{X: 1, Y: 13},
				{X: 1, Y: 19},
			},
			expectedShelters: []aoclib.Point2D{
				{X: 5, Y: 5},
				{X: 5, Y: 11},
				{X: 5, Y: 17},
				{X: 5, Y: 23},
			},
		},
		{
			input: []string{
				"#########################",
				"#@..#...#@....#.#@......#",
				"#.#.#.#.#.#####.#.#.#####",
				"#.#...#.#.#.....#.#.....#",
				"#.#######.#.###.#.#####.#",
				"#...#...#.#...#.#.#...#.#",
				"#.#.#.###.###.#.#.###.#.#",
				"#.#....S#.....#S#...#..S#",
				"#########################",
			},
			expectedRobots: []aoclib.Point2D{
				{X: 1, Y: 1},
				{X: 1, Y: 9},
				{X: 1, Y: 17},
			},
			expectedShelters: []aoclib.Point2D{
				{X: 7, Y: 7},
				{X: 7, Y: 15},
				{X: 7, Y: 23},
			},
		},
	}

	for i, tc := range tt {
		t.Run(fmt.Sprintf("example #%d", i), func(t *testing.T) {
			t.Parallel()
			validateExpectations(t, tc.input, tc.expectedRobots, tc.expectedShelters)

			receivedRobots, receivedShelters := findRobotsAndSheltersInRegion(tc.input)
			assert.Equal(t, tc.expectedRobots, receivedRobots)
			assert.Equal(t, tc.expectedShelters, receivedShelters)
		})
	}
}

func validateExpectations(t *testing.T, input []string, robots []aoclib.Point2D, shelters []aoclib.Point2D) {
	t.Helper()

	for r, robot := range robots {
		if input[robot.X][robot.Y] != '@' {
			t.Fatalf("Robot #%d expected coordinates are incorrect", r)
		}
	}

	for s, shelter := range shelters {
		if input[shelter.X][shelter.Y] != 'S' {
			t.Fatalf("Shelter #%d expected coordinates are incorrect", s)
		}
	}
}

func TestFindShortestPathToEmptyShelter(t *testing.T) {
	tt := []struct {
		region           []string
		startingPosition aoclib.Point2D
		expectedSteps    int
		expectedShelter  aoclib.Point2D
	}{
		{
			region: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
			},
			startingPosition: aoclib.Point2D{X: 1, Y: 1},
			expectedSteps:    8,
			expectedShelter:  aoclib.Point2D{X: 5, Y: 5},
		},
		{
			region: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
			},
			startingPosition: aoclib.Point2D{X: 1, Y: 7},
			expectedSteps:    8,
			expectedShelter:  aoclib.Point2D{X: 5, Y: 11},
		},
		{
			region: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
			},
			startingPosition: aoclib.Point2D{X: 1, Y: 13},
			expectedSteps:    12,
			expectedShelter:  aoclib.Point2D{X: 5, Y: 17},
		},
	}

	for i, tc := range tt {
		t.Run(fmt.Sprintf("example #%d", i), func(t *testing.T) {
			t.Parallel()
			receivedSteps, receivedShelter := findShortestPathToEmptyShelter(stringSliceToRuneSlice2D(tc.region), tc.startingPosition, nil)
			assert.Equal(t, tc.expectedSteps, receivedSteps)
			assert.Equal(t, tc.expectedShelter, receivedShelter)
		})
	}
}

func TestPart1(t *testing.T) {
	tt := []struct {
		input    []string
		expected int
	}{
		{
			input: []string{
				"###################",
				"#@#...#@....#@....#",
				"#.#.#.#.###.#.#####",
				"#...#.#.#.#.#.#...#",
				"#.#####.#.#.#.#.#.#",
				"#....S#...#S#...#S#",
				"###################",
				"",
				"#########################",
				"#@..#.#@....#@..#.#@....#",
				"#.###.#.#####.#.#.#####.#",
				"#.....#.#...#.#.#.#.#...#",
				"#####.#.#.###.###.#.#.###",
				"#....S#....S#....S#....S#",
				"#########################",
				"",
				"#########################",
				"#@..#...#@....#.#@......#",
				"#.#.#.#.#.#####.#.#.#####",
				"#.#...#.#.#.....#.#.....#",
				"#.#######.#.###.#.#####.#",
				"#...#...#.#...#.#.#...#.#",
				"#.#.#.###.###.#.#.###.#.#",
				"#.#....S#.....#S#...#..S#",
				"#########################",
			},
			expected: 48384,
		},
	}

	for _, tc := range tt {
		t.Run("example", func(t *testing.T) {
			received := part1(tc.input)
			assert.Equal(t, tc.expected, received)
		})
	}
}
