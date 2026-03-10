package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5}

	doubled := transform(&numbers, createTransformer(2))

	tripled := transform(&numbers, func(num int) int {
		return num * 3
	})

	fmt.Println("Original:", numbers)
	fmt.Println("Sum:", sum(numbers...))

	fmt.Println("Doubled:", doubled)
	fmt.Println("Sum:", sum(doubled...))

	fmt.Println("Tripled:", tripled)
	fmt.Println("Sum:", sum(tripled...))
}

func transform(numbers *[]int, operation func(int) int) []int {
	transformed := make([]int, len(*numbers))

	for i, num := range *numbers {
		transformed[i] = operation(num)
	}

	return transformed
}

func createTransformer(factor int) func(int) int {
	return func(num int) int {
		return num * factor
	}
}

func sum(numbers ...int) int {
	sum := 0

	for _, num := range numbers {
		sum += num
	}

	return sum
}

// func double(num int) int {
// 	return num * 2
// }

// func triple(num int) int {
// 	return num * 3
// }
