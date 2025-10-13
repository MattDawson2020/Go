package prices

import (
	"fmt"

	"example.com/price-calculator/conversion"
	"example.com/price-calculator/outputmanager"
)

type TaxIncludedPriceJob struct {
	IOManager         outputmanager.OutoutManager `json:"-"`
	TaxRate           float64                     `json:"tax_rate"`
	InputPrices       []float64                   `json:"input_prices"`
	TaxIncludedPrices map[string]string           `json:"tax_included_prices"`
}

func (job *TaxIncludedPriceJob) LoadData() error {
	lines, _ := job.IOManager.ReadLines()

	prices, err := conversion.StringsToFloats(lines)
	if err != nil {
		fmt.Println("Error converting to floats", err)
		return err
	}
	job.InputPrices = prices
	return nil
}

func (job *TaxIncludedPriceJob) Process() error {
	err := job.LoadData()
	if err != nil {
		fmt.Println("Error loading data", err)
		return err
	}
	result := make(map[string]string)

	for _, price := range job.InputPrices {
		taxIncludedPriceJob := price * (1 + job.TaxRate)
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%.2f", taxIncludedPriceJob)
	}

	job.TaxIncludedPrices = result
	job.IOManager.WriteResult(job)
	return nil
}

func NewTaxIncludedPriceJob(outputmanager outputmanager.OutoutManager, taxRate float64) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		IOManager:   outputmanager,
		InputPrices: []float64{10, 20, 30},
		TaxRate:     taxRate,
	}
}
