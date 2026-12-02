package main

import (
	"fmt"
	"slices"

	lib "github.com/suroh1994/aoclib"
)

func main() {
	program := lib.ReadInput(2)

	fmt.Println(distanceTravelled(program))

	fmt.Println(distanceTravelled(amplifyProgram(program)))
}

func distanceTravelled(program string) int {
	var currentPosition rune = 'r'
	mapPositions := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	totalSteps := 0
	steps := 0
	for i := 0; i < len(program); i++ {
		instruction := rune(program[i])
		steps = (mapPositions[instruction] - mapPositions[currentPosition] + 6) % 6
		if steps == 0 {
			steps = 6
		}
		currentPosition = instruction
		totalSteps += steps
	}

	return totalSteps
}

func amplifyProgram(program string) string {
	sortableProgram := make([]rune, len(program))
	copy(sortableProgram, []rune(program))
	slices.SortFunc(sortableProgram, ampedProgramSortFunc)
	return string(sortableProgram)
}

var mapPositionsMaxDistance = map[rune]int{
	'r': 0,
	'o': 5,
	'y': 4,
	'g': 3,
	'b': 2,
	'v': 1,
}

func ampedProgramSortFunc(a, b rune) int {
	return mapPositionsMaxDistance[a] - mapPositionsMaxDistance[b]
}
