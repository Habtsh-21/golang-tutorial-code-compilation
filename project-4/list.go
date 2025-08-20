package main

import "fmt"

func main() {
	tempList := make([]float64, 2)
	tempList[0] = 0.4
	tempList[1] = 0.4
	tempList[2] = 0.4
	tempList[3] = 0.4
	tempList[4] = 0.4

	fmt.Println(tempList)

}

// func main() {
// 	tempList := [4]int{2, 3, 1, 4}
// 	fmt.Println(tempList)
// 	highTemp  := tempList[1:3]
// 	fmt.Println(len(highTemp),cap(highTemp))
// 	highTemp = tempList[1:]
// 	fmt.Println(len(highTemp),cap(highTemp))
// }
