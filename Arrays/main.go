package main

import "fmt"

func main() {

	var myArray [5]int
	fmt.Println("Array sin inicializar", myArray)
	myArray[0] = 1
	myArray[1] = 2
	myArray[2] = 3
	myArray[3] = 5
	myArray[4] = 8
	fmt.Println("Ya con valores seteados")
	fmt.Println(myArray)
	fmt.Printf("El tamanio del arreglo es %d \n", len(myArray))
	fmt.Println("Este es el valor en la posicion 4 del array: ", myArray[3])

	lista := [7]int{1, 2, 3, 5, 8, 13, 21}
	fmt.Println("Lista Original", lista)

	fmt.Println("Dejar que GO establezca el tamanio del array")
	arrayInferido := [...]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	fmt.Println("Original Inferido", arrayInferido)
	fmt.Printf("El tamanio del array inferido es de %d", len(arrayInferido))

}
