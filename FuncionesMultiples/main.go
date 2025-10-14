package main

import "fmt"

func retornaVariosValores(n1, n2 int) (a1, a2, r int) {
	return n1, n2, n1 + n2
}

func main() {

	var num1, num2 int

	fmt.Println("Ingrese el numero1")
	fmt.Scanln(&num1)
	fmt.Println("Ingrese el numero2")
	fmt.Scanln(&num2)

	n1, n2, resultado := retornaVariosValores(num1, num2)
	fmt.Printf("Los numeros sumados fueron %d y %d y el resultado es: %d", n1, n2, resultado)

}
