package main

import (
	"fmt"
	"time"
	// "example.com/tax_calculator/cmdmanager"
	"example.com/tax_calculator/filemanager"
	"example.com/tax_calculator/prices"
)

func main() {
	taxRates := []float64{0.5, 0.07, 0.1, 0.01}
	donechans := make([]chan bool, len(taxRates))
	errorchans := make([]chan error, len(taxRates))

	start := time.Now()
	for index, taxRate := range taxRates {
		donechans[index] = make(chan bool)
		errorchans[index] = make(chan error)

		fm := filemanager.New("prices.txt", fmt.Sprintf("result_%v.json", taxRate))
		// cmdm := cmdmanager.New()
		priceJob := prices.NewTaxIncludedPriceJob(taxRate, fm)
		go priceJob.Process(donechans[index], errorchans[index])

	}
	for index, _ := range donechans {
		select {
		case err := <-errorchans[index]:
			fmt.Println(err)
		case <-donechans[index]:
			fmt.Println("DONE")
		}

	}

	end := time.Now()
	fmt.Println(end.Sub(start))

}
