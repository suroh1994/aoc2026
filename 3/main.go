package main

import (
	"fmt"

	lib "github.com/suroh1994/aoclib"
)

func main() {
	runeMap := lib.ReadInputAsRuneMap(3)
	fmt.Println(countSquares(runeMap))
}

func countSquares(runeMap [][]rune) int {
	totalSquares := 0
	for x := range runeMap {
		for y := range runeMap[x] {
			if runeMap[x][y] != '#' {
				continue
			}
			squareCount := 0
			for z := 1; true; z++ {
				if !lib.IsInBounds(runeMap, x+z, y+z) {
					break
				}

				if runeMap[x+z][y] == '#' && runeMap[x][y+z] == '#' && runeMap[x+z][y+z] == '#' {
					squareCount++
				}
			}
			totalSquares += squareCount
		}
	}

	return totalSquares
}
