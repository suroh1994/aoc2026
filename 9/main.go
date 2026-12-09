package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/suroh1994/aoclib"
)

func main() {
	input := aoclib.ReadInputAsRuneMap(9)
	deducedPCB := simpleDeduce(input)
	fmt.Println(calculatePrintingTime(deducedPCB))
}

func simpleDeduce(pcb [][]rune) [][]rune {
	updates := 1
	for updates > 0 {
		updates = 0
		for x, row := range pcb {
			for y, cell := range row {
				if cell != '.' {
					continue
				}

				cellCoords := aoclib.NewPoint2D(x, y)
				switch {
				case (isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.UP) &&
					isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.RIGHT)) ||
					(isInBoundsAndConnected(pcb, cellCoords, aoclib.DOWN) &&
						isInBoundsAndConnected(pcb, cellCoords, aoclib.LEFT)):
					pcb[x][y] = '7'
					updates++
				case isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.UP) &&
					isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.DOWN) ||
					(isInBoundsAndConnected(pcb, cellCoords, aoclib.RIGHT) &&
						isInBoundsAndConnected(pcb, cellCoords, aoclib.LEFT)):
					pcb[x][y] = '-'
					updates++
				case isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.UP) &&
					isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.LEFT) ||
					(isInBoundsAndConnected(pcb, cellCoords, aoclib.RIGHT) &&
						isInBoundsAndConnected(pcb, cellCoords, aoclib.DOWN)):
					pcb[x][y] = 'F'
					updates++
				case isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.RIGHT) &&
					isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.DOWN) ||
					(isInBoundsAndConnected(pcb, cellCoords, aoclib.UP) &&
						isInBoundsAndConnected(pcb, cellCoords, aoclib.LEFT)):
					pcb[x][y] = 'J'
					updates++
				case isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.RIGHT) &&
					isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.LEFT) ||
					(isInBoundsAndConnected(pcb, cellCoords, aoclib.UP) &&
						isInBoundsAndConnected(pcb, cellCoords, aoclib.DOWN)):
					pcb[x][y] = '|'
					updates++
				case isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.DOWN) &&
					isOutOfBoundsOrUnconnected(pcb, cellCoords, aoclib.LEFT) ||
					(isInBoundsAndConnected(pcb, cellCoords, aoclib.UP) &&
						isInBoundsAndConnected(pcb, cellCoords, aoclib.RIGHT)):
					pcb[x][y] = 'L'
					updates++
				}
			}
		}
	}
	return pcb
}

func isOutOfBoundsOrUnconnected(pcb [][]rune, pov, direction aoclib.Point2D) bool {
	neighbor := pov.Add(direction)
	if !aoclib.IsPosInBounds(pcb, neighbor) {
		return true
	}
	switch direction {
	case aoclib.UP:
		return slices.Contains([]rune{'J', 'L', '-', '#'}, pcb[neighbor.X][neighbor.Y])
	case aoclib.RIGHT:
		return slices.Contains([]rune{'F', 'L', '|', '#'}, pcb[neighbor.X][neighbor.Y])
	case aoclib.DOWN:
		return slices.Contains([]rune{'F', '7', '-', '#'}, pcb[neighbor.X][neighbor.Y])
	case aoclib.LEFT:
		return slices.Contains([]rune{'J', '7', '|', '#'}, pcb[neighbor.X][neighbor.Y])
	default:
		panic("unexpected direction")
	}
}

func isInBoundsAndConnected(pcb [][]rune, pov, direction aoclib.Point2D) bool {
	neighbor := pov.Add(direction)
	if !aoclib.IsPosInBounds(pcb, neighbor) {
		return false
	}
	switch direction {
	case aoclib.UP:
		return slices.Contains([]rune{'F', '7', '|'}, pcb[neighbor.X][neighbor.Y])
	case aoclib.RIGHT:
		return slices.Contains([]rune{'J', '7', '-'}, pcb[neighbor.X][neighbor.Y])
	case aoclib.DOWN:
		return slices.Contains([]rune{'J', 'L', '|'}, pcb[neighbor.X][neighbor.Y])
	case aoclib.LEFT:
		return slices.Contains([]rune{'F', 'L', '-'}, pcb[neighbor.X][neighbor.Y])
	default:
		panic("unexpected direction")
	}
}

func runeMapToString(runes [][]rune) string {
	sb := strings.Builder{}
	for _, row := range runes {
		sb.WriteString(string(row) + "\n")
	}
	return sb.String()
}

var (
	symbolPrintTime = map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
)

func calculatePrintingTime(pcb [][]rune) int {
	time := 0
	for x, row := range pcb {
		for y, cell := range row {
			time += symbolPrintTime[cell] * (1 + (x) + (1000 * y))
		}
	}
	return time
}
