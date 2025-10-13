package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3}
	sliceSum := sumup(1, 2, numbers...)
	fmt.Println("sliceSum")
	fmt.Println(sliceSum)

	sum2 := sumup(1, 2, 3)
	fmt.Println("sum2")
	fmt.Println(sum2)
}

func sumup(firstValue int, secondValue int, numbers ...int) int {
	sum := 0
	fmt.Println(firstValue)
	fmt.Println(secondValue)
	fmt.Println(numbers)
	for _, number := range numbers {
		sum += number
	}
	return sum
}

func sumupSlice(firstValue int, secondValue int, numbers ...int) int {
	sum := 0
	fmt.Println(firstValue)
	fmt.Println(secondValue)
	fmt.Println(numbers)
	for _, number := range numbers {
		sum += number
	}
	return sum
}
