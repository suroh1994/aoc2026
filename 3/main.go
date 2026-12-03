package main

import (
	"fmt"

	lib "github.com/suroh1994/aoclib"
)

func main() {
	runeMap := lib.ReadInputAsRuneMap(3)
	fmt.Println(countSquares(runeMap))
	fmt.Println(countSquaresRotated(runeMap))
}

func countSquares(runeMap [][]rune) int {
	totalSquares := 0
	for x := range runeMap {
		for y := range runeMap[x] {
			if runeMap[x][y] != '#' {
				continue
			}
			squareCount := 0
			for z := 1; z < len(runeMap[0]); z++ {
				squareCount += checkForSquare(runeMap, x, y, z, 0)
			}
			totalSquares += squareCount
		}
	}

	return totalSquares
}

func countSquaresRotated(runeMap [][]rune) int {
	totalSquares := 0
	for x := range runeMap {
		for y := range runeMap[x] {
			if runeMap[x][y] != '#' {
				continue
			}
			squareCount := 0
			// assume squareness of input
			for z := 1; z < len(runeMap[0]); z++ {
				// check straight squares
				squareCount += checkForSquare(runeMap, x, y, z, 0)

				//test diagonals; don't test straight down or we could loop back
				for w := 1; w < z; w++ {
					horizontal := z - w
					vertical := w
					squareCount += checkForSquare(runeMap, x, y, horizontal, vertical)
				}
			}
			totalSquares += squareCount
		}
	}
	return totalSquares
}

func checkForSquare(runeMap [][]rune, x, y, h, v int) int {
	if !lib.IsInBounds(runeMap, x+v, y+h) ||
		!lib.IsInBounds(runeMap, x+v+h, y+h-v) ||
		!lib.IsInBounds(runeMap, x+h, y-v) {
		return 0
	}

	if runeMap[x+v][y+h] == '#' && runeMap[x+v+h][y+h-v] == '#' && runeMap[x+h][y-v] == '#' {
		return 1
	}

	return 0
}
