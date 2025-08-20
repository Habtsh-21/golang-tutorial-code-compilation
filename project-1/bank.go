package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const accFileName = "balance.txt"

func fileWrite(balance float64) {
	bls := fmt.Sprint(balance)
	os.WriteFile(accFileName, []byte(bls), 0123)
}

func fileRead() (float64, error) {
	bls, err1 := os.ReadFile(accFileName)
	if err1 != nil {
		return 1000, errors.New("file doesn't exist")
	}
	balanceString := string(bls)
	balance, err2 := strconv.ParseFloat(balanceString, 64)
	if err2 != nil {
		return 1000, errors.New("can't convert to INT")
	}
	return balance, nil
}
func main() {

	balance, err := fileRead()
	if err != nil {
		fmt.Println("----------------------------")
		fmt.Println(" ERROR")
		fmt.Println(err)

		fmt.Println("----------------------------")
	}
	var index int
	var amount float64

	fmt.Println("----------------------------")
	fmt.Println("    Welcome to Go bank!")
	fmt.Println("----------------------------")

	for {

		intro()
		fmt.Scan(&index)

		if index == 1 {
			fmt.Printf(" --------------------------------\n Balance:%v\n --------------------------------\n", balance)

		} else if index == 2 {
			fmt.Print("Enter the Amount: ")
			fmt.Scan(&amount)
			if amount > balance {
				fmt.Println("Insufficient balance,try again")
				continue
			} else if amount <= 0 {
				fmt.Println("Invalid value,try again")
				continue
			} else {
				balance = balance - amount
				fileWrite(balance)
				fmt.Printf(" --------------------------------\n withdraw successfully\n your current balance:%v\n --------------------------------\n", balance)

			}

		} else if index == 3 {
			fmt.Print("Enter the Amount: ")
			fmt.Scan(&amount)
			if amount < 0 {
				fmt.Printf(" --------------------------------\n Invalid value \n --------------------------------\n")

			} else {
				balance = balance + amount
				fileWrite(balance)
				fmt.Printf(" --------------------------------\n deposit successfully\n your current balance:%v\n --------------------------------\n", balance)

			}

		} else {
			fmt.Println("Thank you for using Go Bank!")
			break
		}
	}

}
