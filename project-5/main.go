package main

import "fmt"

type transformFunc func(value int) int

func main() {

	numbers := []int{1, 2, 3, 4}
	fmt.Println(transformNumbers(&numbers,double))
	fmt.Println(transformNumbers(&numbers,triple))


}

func transformNumbers(numbers *[]int, transformFn transformFunc) []int {
	dNumbers := []int{}
	for _, value := range *numbers {
		dNumbers = append(dNumbers, transformFn(value))
	}
	return dNumbers
}

func double(num int) int {
	return num * 2
}
func triple(num int) int {
	return num * 3
}