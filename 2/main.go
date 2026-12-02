package main

import (
	"fmt"

	lib "github.com/suroh1994/aoclib"
)

const belt = "roygbv"

func main() {
	content := lib.ReadInput(2)
	fmt.Println(distanceTravelled(content))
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
		fmt.Printf("Moved Steps: %d from %q to %q\n", steps, currentPosition, string(instruction))
		currentPosition = instruction
		totalSteps += steps
	}

	return totalSteps
}
