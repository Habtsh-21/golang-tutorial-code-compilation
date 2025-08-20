package prices

import (
	"fmt"
	"example.com/tax_calculator/conversion"
	"example.com/tax_calculator/iomanager"
)

type TaxIncludedPriceJob struct {
	TaxRate           float64 
	InputPrices       []float64
	TaxIncludedPrices map[string]float64  
	IOManager  iomanager.IOManager
}

func (Job *TaxIncludedPriceJob) LoadData()  error{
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

func (Job *TaxIncludedPriceJob) Process() error {
	 err := Job.LoadData()
	 if(err != nil){
		return err
	 }
	result := make(map[string]float64)
	for _, price := range Job.InputPrices {
		result[fmt.Sprintf("%.2f", price)] = price * (1 + Job.TaxRate)
	}
	 Job.TaxIncludedPrices = result
	 return Job.IOManager.WriteResult(Job)
}

func NewTaxIncludedPriceJob(taxRate float64,io  iomanager.IOManager) *TaxIncludedPriceJob {
	return &TaxIncludedPriceJob{
		TaxRate: taxRate,
		IOManager: io,
	}
}
