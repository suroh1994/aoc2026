package main

import (
	"aoc2026/lib"
	"fmt"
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

	var highest [3]struct {
		number, count int
	}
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
	}

	fmt.Println(highest[0].number * highest[1].number * highest[2].number)
}
