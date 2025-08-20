package cmdmanager

import "fmt"

type CMDManager struct {
}


func (cmd CMDManager) ReadFile() ([]string, error) {
	fmt.Println("Please Enter a prices,Press ENTER to confirm and 0 to EXIT")

	prices := []string{}
	var price string
	for price != "0" {
		fmt.Print("Price: ")
		fmt.Scan(&price)
		prices = append(prices, price)
	}

	return prices, nil

}

func (cmd CMDManager) WriteResult(data any) error {
	fmt.Println(data)
	return nil
}

func New() CMDManager {
	return CMDManager{}
}
