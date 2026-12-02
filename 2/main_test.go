package main

import (
	"fmt"
	"testing"
)

func TestDistanceTravelled(t *testing.T) {
	input := "obbvb"
	output := distanceTravelled(input)
	if output != 16 {
		fmt.Println("Expected 16, got ", output)
		t.Fail()
	}
	input = "roygbv"
	output = distanceTravelled(input)
	if output != 11 {
		fmt.Println("Expected 11, got ", output)
		t.Fail()
	}
	input = "vbgyor"
	output = distanceTravelled(input)
	if output != 30 {
		fmt.Println("Expected 30, got ", output)
		t.Fail()
	}
	input = "vvvvvv"
	output = distanceTravelled(input)
	if output != 35 {
		fmt.Println("Expected 35, got ", output)
		t.Fail()
	}
}