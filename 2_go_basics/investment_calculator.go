package main

import (
	"fmt"
	"math"
)

func calc() {
	const inflationRate float64 = 2.5
	var investmentAmount float64 = 0
	var years float64 = 0
	expectedReturnRate := 5.5

	fmt.Print("Enter your investment amount: ")
	fmt.Scan((&investmentAmount))

	fmt.Print("Enter your expected return rate: ")
	fmt.Scan((&expectedReturnRate))

	fmt.Print("Enter your investment period: ")
	fmt.Scan((&years))

	futureValue := investmentAmount * math.Pow(1+expectedReturnRate/100, years)
	futureRealValue := futureValue / math.Pow(1 + inflationRate / 100, years)
	fmt.Println((futureValue))
	fmt.Println((futureRealValue))
}
