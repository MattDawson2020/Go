package main

import (
	"fmt"
	"math/rand/v2"

	"example.com/price-calculator/cmdmanager"
	"example.com/price-calculator/filemanager"
	"example.com/price-calculator/outputmanager"
	"example.com/price-calculator/prices"
)

func main() {
	taxRates := []float64{0, 0.07, 0.1, 0.15}
	min := 1
	max := 2
	randomNum := rand.IntN(max-min+1) + min
	for _, taxRate := range taxRates {
		filemanager := filemanager.New("prices/prices.txt", fmt.Sprintf("result_%.0f.json", taxRate*100))
		cmdm := cmdmanager.New()

		var outputmanager outputmanager.OutoutManager
		if randomNum == 1 {
			outputmanager = filemanager
		} else {
			outputmanager = cmdm
		}

		priceJob := prices.NewTaxIncludedPriceJob(outputmanager, taxRate)
		err := priceJob.Process()
		if err != nil {
			fmt.Println("Error processing job", err)
			return
		}
	}

}
