package main

import (
	"fmt"
	"math"
)

func main() {
	const inflationRate = 2.5

	var investmentAmount float64
	expectedReturnRate := 5.5
	years := 10.0

	fmt.Print("Investment amount: ")
	fmt.Scan(&investmentAmount)

	// var futureValue = float64(investmentAmount) * math.Pow(1+expectedReturnRate/100, float64(years)) // Type conversion
	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureRealValue := futureValue / math.Pow(1+inflationRate/100, years)

	// info1 := fmt.Sprintf("Investment Amount: %.2f", investmentAmount)
	// info2 := fmt.Sprintf("Expected Return Rate: %.2f%%", expectedReturnRate)

	fmt.Printf("Future Value (Nominal): %.2f\n", futureValue)
	fmt.Printf("Future Value (Real): %.2f\n", futureRealValue)
}
