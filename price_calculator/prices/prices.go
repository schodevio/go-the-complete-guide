package prices

import (
	"fmt"

	"schodev.it/price-calculator/conversion"
	"schodev.it/price-calculator/filemanager"
)

type TaxIncludedPriceJob struct {
	IOManager         *filemanager.FileManager `json:"-"`
	TaxRate           float64                  `json:"tax_rate"`
	InputPrices       []float64                `json:"input_prices"`
	TaxIncludedPrices map[string]string        `json:"tax_included_prices"`
}

func NewTaxIncludedPriceJob(fm *filemanager.FileManager, taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		IOManager:   fm,
		TaxRate:     taxRate,
		InputPrices: []float64{10, 20, 30},
	}
}

func (job *TaxIncludedPriceJob) LoadData() error {
	// Open file
	lines, err := job.IOManager.ReadLines()

	if err != nil {
		return err
	}

	// Convert line values to float
	prices, err := conversion.StringsToFloats(lines)

	if err != nil {
		return err
	}

	job.InputPrices = prices
	return nil
}

func (job *TaxIncludedPriceJob) Process() error {
	err := job.LoadData()

	if err != nil {
		return err
	}

	result := make(map[string]string)

	for _, price := range job.InputPrices {
		taxIncludedPrice := price * (1 + job.TaxRate)
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%.2f", taxIncludedPrice)
	}

	job.TaxIncludedPrices = result
	return job.IOManager.WriteJSON(job)
}
