package main

import (
	"math"
	"slices"

	"github.com/suroh1994/aoclib"
)

func splitInputIntoRegions(input []string) [][]string {
	var regions [][]string
	regionIndex := 0
	regionStartIndex := 0
	for i, line := range input {
		if line == "" {
			regions = append(regions, input[regionStartIndex:i])
			regionStartIndex = i + 1
			regionIndex++
		}
	}
	if regionStartIndex < len(input) {
		regions = append(regions, input[regionStartIndex:])
	}
	return regions
}

func findRobotsAndSheltersInRegion(region []string) (robots []aoclib.Point2D, shelters []aoclib.Point2D) {
	for x, line := range region {
		for y, char := range line {
			if char == '@' {
				robots = append(robots, aoclib.Point2D{X: x, Y: y})
			}
			if char == 'S' {
				shelters = append(shelters, aoclib.Point2D{X: x, Y: y})
			}
		}
	}
	return
}

var (
	directions = []aoclib.Point2D{aoclib.UP, aoclib.RIGHT, aoclib.DOWN, aoclib.LEFT}
)

type trace struct {
	currentPosition aoclib.Point2D
	pastPositions   []aoclib.Point2D
}

func findShortestPathToEmptyShelter(region [][]rune, startingPosition aoclib.Point2D, occupiedShelters []aoclib.Point2D) (int, aoclib.Point2D) {
	ts := []trace{{currentPosition: startingPosition, pastPositions: []aoclib.Point2D{startingPosition}}}

	shortestSolution := math.MaxInt
	var shelterForShortestPath aoclib.Point2D
	for len(ts) > 0 {
		t := ts[0]
		ts = ts[1:]
		// path already too long, drop it
		if len(t.pastPositions) > shortestSolution {
			continue
		}

		// we found a shelter
		if region[t.currentPosition.X][t.currentPosition.Y] == 'S' {
			// it is already occupied, can't move here
			if slices.Contains(occupiedShelters, t.currentPosition) {
				continue
			}

			shortestSolution = min(shortestSolution, len(t.pastPositions))
			shelterForShortestPath = t.currentPosition
			continue
		}

		// test all neighbors next
		for _, dir := range directions {
			newPosition := startingPosition.Add(dir)
			if !aoclib.IsPosInBounds(region, newPosition) {
				continue
			}

			if region[newPosition.X][newPosition.Y] == '#' {
				continue
			}

			ts = append(ts, trace{currentPosition: newPosition, pastPositions: append(t.pastPositions, newPosition)})
		}
	}
	return shortestSolution, shelterForShortestPath
}

func stringSliceToRuneSlice2D(input []string) [][]rune {
	output := make([][]rune, len(input))
	for i, line := range input {
		output[i] = []rune(line)
	}
	return output
}
