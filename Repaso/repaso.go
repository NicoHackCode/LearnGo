package main

import (
	"fmt"
)

func main() {
	fmt.Println("Repasando GO")
	fmt.Println("Repaso Slices")

	mySlice := make([]string, 5)

	mySlice[2] = "Nico"
	mySlice[4] = "Grecia"
	fmt.Println(mySlice)
	fmt.Println(len(mySlice))
	for iterator := range mySlice {
		fmt.Printf("El valor en la ieraci[o]n es %d y lo que tiene es: %s \n", iterator, mySlice[iterator])
	}
}
