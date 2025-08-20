package main

import (
	"fmt"
	// "example.com/tax_calculator/cmdmanager"
	"example.com/tax_calculator/filemanager"
	"example.com/tax_calculator/prices"
)

func main() {
	taxRates := []float64{0.5, 0.07, 0.1, 0.01}

	for _, taxRate := range taxRates {
		fm :=  filemanager.New("prices.txt", fmt.Sprintf("result_%v.json", taxRate))
		// cmdm := cmdmanager.New()
		priceJob := prices.NewTaxIncludedPriceJob(taxRate,fm)
		 err := priceJob.Process()
		 if(err != nil){
			fmt.Println(err)
		 }
	}
}

