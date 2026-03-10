package main

import (
	"fmt"

	"schodev.it/price-calculator/filemanager"
	"schodev.it/price-calculator/prices"
)

func main() {
	// prices := []float64{10, 20, 30}
	taxRates := []float64{0, 0.07, 0.1, 0.15}

	// result := make(map[float64][]float64, len(taxRates))

	for _, taxRate := range taxRates {
		outputFilename := fmt.Sprintf("output_%.0f.json", taxRate*100)
		fm := filemanager.New("prices.txt", outputFilename)

		job := prices.NewTaxIncludedPriceJob(fm, taxRate)
		err := job.Process()

		if err != nil {
			fmt.Println("Error processing job: " + err.Error())
			return
		}
	}
}
