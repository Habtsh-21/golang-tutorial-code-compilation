package prices

import (
	"errors"
	"fmt"

	"example.com/tax_calculator/conversion"
	"example.com/tax_calculator/iomanager"
)

type TaxIncludedPriceJob struct {
	TaxRate           float64
	InputPrices       []float64
	TaxIncludedPrices map[string]float64
	IOManager         iomanager.IOManager
}

func (Job *TaxIncludedPriceJob) LoadData() error {
	stringVal, err := Job.IOManager.ReadFile()
	if err != nil {
		return err
	}
	result, err := conversion.StringToFloat(stringVal)
	if err != nil {
		return err
	}

	Job.InputPrices = result
	return nil

}

func (Job *TaxIncludedPriceJob) Process(doneChan chan bool, errorChan chan error) {
	err := Job.LoadData()
	if Job.TaxRate == 0.1 {
		err = errors.New("test Error")

	}
	if err != nil {
		errorChan <- err
		return
	}
	result := make(map[string]float64)
	for _, price := range Job.InputPrices {
		result[fmt.Sprintf("%.2f", price)] = price * (1 + Job.TaxRate)
	}
	Job.TaxIncludedPrices = result
	if Job.IOManager.WriteResult(Job) != nil {
		errorChan <- Job.IOManager.WriteResult(Job)
		return
	}
	doneChan <- true
}

func NewTaxIncludedPriceJob(taxRate float64, io iomanager.IOManager) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		TaxRate:   taxRate,
		IOManager: io,
	}
}
