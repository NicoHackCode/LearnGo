package main

import "fmt"

func suma(a, b, c int) int {
	return a + b + c
}

func main() {

	var num1, num2, num3 int

	fmt.Println("Ingrese el numero 1")
	fmt.Scanln(&num1)
	fmt.Println("Ingrese el numero 2")
	fmt.Scanln(&num2)
	fmt.Println("Ingrese el numero 3")
	fmt.Scanln(&num3)

	resultado := suma(num1, num2, num3)
	fmt.Println("El resultado de la suma es: ", resultado)
}
