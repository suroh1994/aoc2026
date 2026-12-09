package main

import (
	"fmt"
	"slices"

	"github.com/suroh1994/aoclib"
)

func main() {
	input := aoclib.ReadInputAsLines(8)
	fmt.Println(generatePassword(input))
	fmt.Println(generatePasswordV2(input))
}

func generatePassword(settings []string) string {
	seed := settings[0][6:]
	start := aoclib.MustParseToInt(settings[1][16:])
	length := aoclib.MustParseToInt(settings[2][17:])

	// buffer for new additions
	bufferSize := calculateCopyBufferSize(len(seed), start, length-1)
	copyBuffer := make([]rune, bufferSize)

	// generator output memory
	output := make([]rune, 2*bufferSize-1)
	copy(output, []rune(seed))
	outputEnd := len(seed)

	for i := 1; outputEnd < 2*bufferSize-1; i++ {
		from := i - 1
		to := from + i
		copy(copyBuffer, output[from:to])
		slices.Reverse(copyBuffer[:i])
		copy(output[outputEnd:], copyBuffer[:i])
		outputEnd = outputEnd + i
	}
	passwordStartIndex := startIndexPasswordInFinalBuffer(len(seed), start, bufferSize)

	password := ""
	if passwordStartIndex < 0 {
		copy(copyBuffer, output[bufferSize-2:len(output)-1])
		slices.Reverse(copyBuffer)
		password += string(copyBuffer[len(copyBuffer)+passwordStartIndex])

		passwordStartIndex = 0
	}
	copy(copyBuffer, output[bufferSize-1:])
	slices.Reverse(copyBuffer)
	password += string(copyBuffer[passwordStartIndex : passwordStartIndex+length-len(password)])
	return password
}

func generatePasswordV2(settings []string) string {
	seed := settings[0][6:]
	start := aoclib.MustParseToInt(settings[1][16:]) + 100000000000000
	length := aoclib.MustParseToInt(settings[2][17:])

	// buffer for new additions
	bufferSize := calculateCopyBufferSize(len(seed), start, length-1)
	copyBuffer := make([]rune, bufferSize)

	// generator output memory
	output := make([]rune, 2*bufferSize-1)
	copy(output, []rune(seed))
	outputEnd := len(seed)

	for i := 1; outputEnd < 2*bufferSize-1; i++ {
		from := i - 1
		to := from + i
		copy(copyBuffer, output[from:to])
		slices.Reverse(copyBuffer[:i])
		copy(output[outputEnd:], copyBuffer[:i])
		outputEnd = outputEnd + i
	}
	passwordStartIndex := startIndexPasswordInFinalBuffer(len(seed), start, bufferSize)

	password := ""
	if passwordStartIndex < 0 {
		copy(copyBuffer, output[bufferSize-2:len(output)-1])
		slices.Reverse(copyBuffer)
		password += string(copyBuffer[len(copyBuffer)+passwordStartIndex])

		passwordStartIndex = 0
	}
	copy(copyBuffer, output[bufferSize-1:])
	slices.Reverse(copyBuffer)
	password += string(copyBuffer[passwordStartIndex : passwordStartIndex+length-len(password)])
	return password
}

func calculateCopyBufferSize(startSize, passwordOffset, passwordLength int) int {
	lastRelevantIndex := passwordOffset + passwordLength

	outputSize := startSize
	i := 0
	for outputSize < lastRelevantIndex {
		i++
		outputSize += i
	}
	return i
}

func startIndexPasswordInFinalBuffer(startSize, passwordOffset, finalBufferSize int) int {
	// Gauss formular for summing consecutive numbers
	sumToBufferSize := (finalBufferSize * (finalBufferSize + 1)) / 2
	absoluteWordLength := startSize + sumToBufferSize
	tailLength := absoluteWordLength - passwordOffset
	return finalBufferSize - tailLength - 1
}
