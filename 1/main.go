package main

import (
	"aoc2026/lib"
	"fmt"
	"math"
)

func main() {
	input := lib.ReadInputAsLines(1)

	occurances := make(map[int]int)
	for _, line := range input {
		i := lib.MustParseToInt(line)
		if count, exists := occurances[i]; exists {
			occurances[i] = count + 1
		} else {
			occurances[i] = 1
		}
	}

	type occurance struct {
		number, count int
	}

	var highest [3]occurance
	lowest := [3]occurance{{0, math.MaxInt}, {0, math.MaxInt}, {0, math.MaxInt}}
	for k, v := range occurances {
		for i := 0; i < 3; i++ {
			if v > highest[i].count {
				for j := 2; j > i; j-- {
					highest[j].number = highest[j-1].number
					highest[j].count = highest[j-1].count
				}

				highest[i].number = k
				highest[i].count = v
				break
			}
		}
		for i := 0; i < 3; i++ {
			if v < lowest[i].count {
				for j := 2; j > i; j-- {
					lowest[j].number = lowest[j-1].number
					lowest[j].count = lowest[j-1].count
				}

				lowest[i].number = k
				lowest[i].count = v
				break
			}
		}
	}

	fmt.Println(highest[0].number * highest[1].number * highest[2].number)
	fmt.Println(lowest[0].number * lowest[1].number * lowest[2].number)
}
