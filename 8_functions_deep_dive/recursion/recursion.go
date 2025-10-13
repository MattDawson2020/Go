package main

import (
	"fmt"
	"math/big"
)

func main() {
	fact := factorial(50)
	fmt.Println(fact)
}

func factorial(number int) *big.Int {
	if number == 0 {
		return big.NewInt(1)
	}
	result := big.NewInt(int64(number))
	return result.Mul(result, factorial(number-1))
}

// factorial of 5 => 5 * 4 * 3 * 2 * 1 => 120
// factorial of 0 => 1
// factorial of 1 => 1
// factorial of 2 => 2 * 1 = 2
// factorial of 3 => 3 * 2 * 1 = 6
// factorial of 4 => 4 * 3 * 2 * 1 = 24
// factorial of 5 => 5 * 4 * 3 * 2 * 1 = 120
