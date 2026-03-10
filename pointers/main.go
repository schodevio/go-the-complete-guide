package main

import (
	"fmt"
)

func getAdultYears(age *int) int {
	return *age - 18
}

func main() {
	age := 32
	agePointer := &age

	// fmt.Printf("Age: %v\n", age)
	// fmt.Printf("Adult years: %v\n", getAdultYears(age))
	fmt.Printf("Age: %v\n", *agePointer)
	fmt.Printf("Adult years: %v\n", getAdultYears(agePointer))
}
