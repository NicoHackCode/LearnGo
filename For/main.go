package main

import (
	"fmt"
)

func main() {
	i := 1

	for i <= 10 {
		fmt.Println("This repeat ", i)
		i++
	}
	fmt.Println("-------------------")
	for numero := 0; numero <= 10; numero++ {
		fmt.Println("Manera 2 de hacer un for")
		fmt.Println(numero)
	}
	fmt.Println("-------------------")
	fmt.Println("Manera 3 de hacer un for")
	for rango := range 5 {
		fmt.Println("Range", rango)
	}

	fmt.Println("For como while")

	counter := 0

	for {
		fmt.Printf("Se imprime %d veces\n", counter)
		if counter == 15 {
			break
		}
		counter++
	}

	fmt.Println("-------------------")
	for iteracion := range 12 {
		if iteracion%2 != 0 {
			fmt.Printf("Sigue en la secuencia el numero %d \n", iteracion)
			continue
		}
	}
}
