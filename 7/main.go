package main

import (
	"fmt"
	"regexp"

	"github.com/suroh1994/aoclib"
)

func main() {
	input := aoclib.ReadInputAsLines(7)
	x, y := find(input, "SHOVEL")
	fmt.Printf("%d,%d\n", x, y)
}

var (
	absRegExp     = regexp.MustCompile("^([A-Z]+) is at (\\d+),(\\d+)")
	relRegExp     = regexp.MustCompile("^([A-Z]+) is ([+-]\\d+),([+-]\\d+) from ([A-Z]+)")
	betweenRegExp = regexp.MustCompile("^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)")
)

func find(connections []string, elementID string) (int, int) {
	posMap := make(map[string]func() (int, int), len(connections))
	for _, conn := range connections {
		switch {
		case absRegExp.MatchString(conn):
			matches := absRegExp.FindAllStringSubmatch(conn, 3)
			id := matches[0][1]
			absX := aoclib.MustParseToInt(matches[0][2])
			absY := aoclib.MustParseToInt(matches[0][3])
			posMap[id] = absPosition(absX, absY)
		case relRegExp.MatchString(conn):
			matches := relRegExp.FindAllStringSubmatch(conn, 4)
			id := matches[0][1]
			offsetX := aoclib.MustParseToInt(matches[0][2])
			offsetY := aoclib.MustParseToInt(matches[0][3])
			refId := matches[0][4]
			posMap[id] = relPosition(&posMap, refId, offsetX, offsetY)
		case betweenRegExp.MatchString(conn):
			matches := betweenRegExp.FindAllStringSubmatch(conn, 3)
			id := matches[0][1]
			refA := matches[0][2]
			refB := matches[0][3]
			posMap[id] = betweenPosition(&posMap, refA, refB)
		}
	}

	return posMap[elementID]()
}

func absPosition(x, y int) func() (int, int) {
	return func() (int, int) {
		return x, y
	}
}

func relPosition(elementMap *map[string]func() (int, int), referenceID string, offsetX, offsetY int) func() (int, int) {
	return func() (int, int) {
		referenceX, referenceY := (*elementMap)[referenceID]()
		return referenceX + offsetX, referenceY + offsetY
	}
}

func betweenPosition(elementMap *map[string]func() (int, int), referenceIDA, referenceIDB string) func() (int, int) {
	return func() (int, int) {
		aX, aY := (*elementMap)[referenceIDA]()
		bX, bY := (*elementMap)[referenceIDB]()
		return (aX + bX) / 2, (aY + bY) / 2
	}
}
