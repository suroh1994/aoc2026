package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/suroh1994/aoclib"
)

func main() {
	input := aoclib.ReadInput(5)
	fmt.Println(sumGeneratableNumbers(input))
}

var (
	appendExp  = regexp.MustCompile(`^\[(\d+)\]$`)
	multExp    = regexp.MustCompile(`^\[\*(\d+)\]$`)
	divExp     = regexp.MustCompile(`^\[/(\d+)\]$`)
	replaceExp = regexp.MustCompile(`^\[(\d+)->(\d+)\]$`)
)

func sumGeneratableNumbers(input string) int {
	instructions := strings.Split(input, " ")
	var functions []func(int) int
	for _, instruction := range instructions {
		switch {
		case instruction == "[oct]":
			functions = append(functions, octFunc)
		case instruction == "[bksp]":
			functions = append(functions, bkspFunc)
		case appendExp.MatchString(instruction):
			match := appendExp.FindString(instruction)
			functions = append(functions, appendFuncGenerator(match[1:len(match)-1]))
		case multExp.MatchString(instruction):
			match := multExp.FindString(instruction)
			functions = append(functions, multFuncGenerator(match[2:len(match)-1]))
		case divExp.MatchString(instruction):
			match := divExp.FindString(instruction)
			functions = append(functions, divFuncGenerator(match[2:len(match)-1]))
		case replaceExp.MatchString(instruction):
			numbers := replaceExp.FindAllStringSubmatch(instruction, 1)[0][1:]
			if len(numbers) < 2 {
				panic("did not match 2 numbers in: " + instruction)
			}
			functions = append(functions, replaceFuncGenerator(numbers[0], numbers[1]))
		}
	}

	numbers := generateAllTripleFuncNumbers(functions)
	sum := 0
	for _, number := range numbers {
		sum += number
	}
	return sum
}

func appendFuncGenerator(number string) func(int) int {
	value := aoclib.MustParseToInt(number)
	return func(state int) int {
		return state*10 + value
	}
}

func multFuncGenerator(number string) func(int) int {
	value := aoclib.MustParseToInt(number)
	return func(state int) int {
		return state * value
	}
}

func divFuncGenerator(number string) func(int) int {
	value := aoclib.MustParseToInt(number)
	return func(state int) int {
		return state / value
	}
}

func replaceFuncGenerator(numberOld, numberNew string) func(int) int {
	return func(state int) int {
		stateString := strconv.Itoa(state)
		stateString = strings.ReplaceAll(stateString, numberOld, numberNew)
		return aoclib.MustParseToInt(stateString)
	}
}

func octFunc(state int) int {
	return aoclib.MustParseToInt(fmt.Sprintf("%o", state))
}

func bkspFunc(state int) int {
	return state / 10
}

func generateAllTripleFuncNumbers(functions []func(int) int) []int {
	generatedNumbers := map[int]any{}
	for _, x := range functions {
		for _, y := range functions {
			for _, z := range functions {
				generatedNumbers[x(y(z(0)))] = true
			}
		}
	}

	result := make([]int, 0, len(generatedNumbers))
	for key := range generatedNumbers {
		result = append(result, key)
	}
	return result
}
