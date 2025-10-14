package main

import (
	"fmt"
)

func main() {

	fmt.Println("Variables")
	var num1 int = 10
	num2 := 20
	num3 := 32
	fmt.Println("Look the three numbers")
	fmt.Println(num1, num2, num3)
	var integerNumb1 int = 10
	var doubleNum1 float32 = 5.5

	resultOperationIntegerAndDouble := integerNumb1 + int(doubleNum1)
	fmt.Println(resultOperationIntegerAndDouble)
	var nombre string = "Nico"
	apellido := "Florez"
	nombreCompleto := nombre + " " + apellido
	fmt.Println(nombreCompleto)

}
