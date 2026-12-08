package main

import (
	"fmt"
	"slices"

	"github.com/suroh1994/aoclib"
)

func main() {
	input := aoclib.ReadInputAsLines(8)
	fmt.Println(generatePassword(input))
}

func generatePassword(settings []string) string {
	seed := settings[0][6:]
	start := aoclib.MustParseToInt(settings[1][16:])
	length := aoclib.MustParseToInt(settings[2][17:])

	src := seed
	for i := 1; len(src) < start+length; i++ {
		from := i - 1
		to := from + i
		appendix := []rune(src[from:to])
		slices.Reverse(appendix)
		src = src + string(appendix)
	}
	return src[start-1 : start+length-1]
}
