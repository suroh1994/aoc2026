package main

import (
	"fmt"
	"strings"

	lib "github.com/suroh1994/aoclib"
)

func main() {
	lines := lib.ReadInputAsLines(4)
	totalCount := 0
	for _, line := range lines {
		instructionCount := findShortestPattern(line)
		totalCount += instructionCount
	}
	fmt.Println(totalCount)

	var completeBarCode strings.Builder
	for _, line := range lines {
		completeBarCode.WriteString(line)
	}
	fmt.Println(findShortestPattern(completeBarCode.String()))
}

func findShortestPattern(input string) int {
	for i := 1; i < len(input); i++ {
		substr := []rune(input[:i])

		var matches bool
		segmentNum := 1
		for {
			segmentStart := len(substr) * segmentNum
			segmentEnd := min(len(substr)*(segmentNum+1), len(input))
			segment := []rune(input[segmentStart:segmentEnd])
			substr, matches = compareAndUpdate(segment, substr)

			if !matches {
				break
			}

			if segmentEnd == len(input) {
				return len(substr)
			}

			segmentNum++
		}
	}
	return len(input)
}

func compareAndUpdate(segment, pattern []rune) ([]rune, bool) {
	for i := range segment {
		if segment[i] == '?' {
			continue
		}
		if segment[i] == pattern[i%len(pattern)] {
			continue
		}
		if pattern[i%len(pattern)] == '?' {
			pattern[i%len(pattern)] = segment[i]
		} else {
			return nil, false
		}
	}
	return pattern, true
}
