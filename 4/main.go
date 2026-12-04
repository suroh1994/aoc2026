package main

import (
	"fmt"
	"math"

	lib "github.com/suroh1994/aoclib"
)

func main() {
	lines := lib.ReadInputAsLines(4)
	totalCount := 0
	for i, line := range lines {
		instructionCount := findShortestPattern(line)
		fmt.Printf("Line #%d completed: %d instructions\n", i+1, instructionCount)
		totalCount += instructionCount
	}
	fmt.Println(totalCount)
}

var validCharset = "roygbv" //[]rune{'r', 'o', 'y', 'g', 'b', 'v'}

type Option struct {
	instructions string
	prevMatches  int
}

func findShortestPattern(input string) int {
	possibleSolutions := make([]Option, len(validCharset))
	for i, option := range validCharset {
		possibleSolutions[i] = Option{
			instructions: string(option),
			prevMatches:  0,
		}
	}

	minSolution := math.MaxInt
	for len(possibleSolutions) > 0 {
		toCheck := possibleSolutions[0]
		possibleSolutions = possibleSolutions[1:]
		if len(toCheck.instructions) > minSolution {
			continue
		}

		matches := checkPatternMatch(input, toCheck.instructions)
		if matches < len(toCheck.instructions) {
			continue
		}

		if matches == len(input) {
			minSolution = min(minSolution, len(toCheck.instructions))
			continue
		}

		for _, option := range validCharset {
			possibleSolutions = append(possibleSolutions, Option{
				instructions: toCheck.instructions + string(option),
				prevMatches:  matches,
			})
		}
	}
	return minSolution
}

func checkPatternMatch(input string, instructions string) int {
	characterCount := len(instructions)
	for i := range input {
		if input[i] == '?' {
			continue
		}
		if input[i] != instructions[i%characterCount] {
			return i
		}
	}
	return len(input)
}
