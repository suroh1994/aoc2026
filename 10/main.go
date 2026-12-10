package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/suroh1994/aoclib"
)

func main() {
	input := aoclib.ReadInputAsLines(10)

	fmt.Println(part1(input))
}

func part1(input []string) int {
	regions := splitInputIntoRegions(input)
	result := 1
	for _, region := range regions {
		robots, _ := findRobotsAndSheltersInRegion(region)
		regionMap := stringSliceToRuneSlice2D(region)
		var occupiedShelters []aoclib.Point2D
		stepsInRegion := 0
		for _, robot := range robots {
			steps, shelter := findShortestPathToEmptyShelter(regionMap, robot, occupiedShelters)
			occupiedShelters = append(occupiedShelters, shelter)
			stepsInRegion += steps
		}
		result *= stepsInRegion
	}
	return result
}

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
	shortestRoute [][]int
}

func findShortestPathToEmptyShelter(region [][]rune, startingPosition aoclib.Point2D, occupiedShelters []aoclib.Point2D) (int, aoclib.Point2D) {
	t := trace{shortestRoute: make([][]int, len(region))}
	for x := range region {
		t.shortestRoute[x] = make([]int, len(region[x]))
		for y := range region[x] {
			t.shortestRoute[x][y] = math.MaxInt
		}
	}
	t.shortestRoute[startingPosition.X][startingPosition.Y] = 0
	nextPositions := []aoclib.Point2D{startingPosition}

	shortestSolution := math.MaxInt
	var shelterForShortestPath aoclib.Point2D
	for len(nextPositions) > 0 {
		currentPosition := nextPositions[0]
		nextPositions = nextPositions[1:]
		// path already too long, drop it
		if t.shortestRoute[currentPosition.X][currentPosition.Y] > shortestSolution {
			continue
		}

		// we found a shelter
		if region[currentPosition.X][currentPosition.Y] == 'S' {
			// it is already occupied, can't move here
			if slices.Contains(occupiedShelters, currentPosition) {
				continue
			}

			shortestSolution = min(shortestSolution, t.shortestRoute[currentPosition.X][currentPosition.Y])
			shelterForShortestPath = currentPosition
			continue
		}

		// test all neighbors next
		shortestRouteToNeighbor := t.shortestRoute[currentPosition.X][currentPosition.Y] + 1
		for _, dir := range directions {
			neighbor := currentPosition.Add(dir)
			if !aoclib.IsPosInBounds(region, neighbor) {
				continue
			}

			if region[neighbor.X][neighbor.Y] == '#' {
				continue
			}

			if t.shortestRoute[neighbor.X][neighbor.Y] <= shortestRouteToNeighbor {
				continue
			}

			t.shortestRoute[neighbor.X][neighbor.Y] = shortestRouteToNeighbor
			nextPositions = append(nextPositions, neighbor)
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
