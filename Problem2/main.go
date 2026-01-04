// https://projecteuler.net/problem=2
package main

import "fmt"

func main() {

	num1 := 1
	num2 := 2

	totalSum := 2 // include the first even Fibonacci number

	for {
		fibNo := num1 + num2

		if fibNo > 4000000 {
			break
		}

		if fibNo%2 == 0 {
			totalSum += fibNo
		}

		num1 = num2
		num2 = fibNo
	}

	fmt.Println(totalSum)
}
