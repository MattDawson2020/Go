package main

import "fmt"

type Product struct {
	ID    string
	Name  string
	Price float64
}

func main() {
	prices := []float64{10.99, 8.99}
	prices[1] = 9.99

	prices = append(prices, 5.99, 12.99, 29.99, 100.10)
	discountPrices := []float64{101.99, 80.99, 20.59}
	prices = append(prices, discountPrices...)
	fmt.Println(prices)

}

// func main() {
// 	prices := [6]float64{10.99, 8.99, 45.99, 20.0}
// 	fmt.Println(prices)
// 	fmt.Println(prices[2])

// 	featuredPrices := prices[1:3]
// 	fmt.Println(featuredPrices)

// 	fmt.Println("--------------------------------")
// 	secondSlice := prices[2:]
// 	thirdSlice := prices[:2]
// 	fmt.Println(secondSlice)
// 	fmt.Println(thirdSlice)
// 	fmt.Println("--------------------------------")

// 	secondSlice[1] = 100.0
// 	fmt.Println(secondSlice)
// 	fmt.Println(prices)
// 	fmt.Println("--------------------------------")

// }
