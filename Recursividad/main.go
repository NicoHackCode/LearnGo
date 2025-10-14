package main

import "fmt"

func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

func main() {

	saberFactorial := 7
	fmt.Printf("Factorial de %d es %d \n", saberFactorial, factorial(saberFactorial))
	var fibonacci func(numerBase int) int
	fibonacci = func(n int) int {
		if n < 2 {
			return n
		}

		return fibonacci(n-1) + fibonacci(n-2)
	}

	fmt.Printf("El Fibonacci de %d es %d \n", saberFactorial, fibonacci(7))
	fmt.Println("Fin programa")
}
