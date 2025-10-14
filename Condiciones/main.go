package main

import "fmt"

func main() {
	nombre := "Nico"
	edad := 36

	if nombre == "Nico" {
		fmt.Println("Hola Nico")
	} else {
		fmt.Println("Hola desconocido")
	}

	if edad > 17 {
		fmt.Println("Ya puedes votar !")
	} else {
		fmt.Println("No estas en edad para votar")
	}

	if numero := 13; numero < 0 {
		fmt.Println("El numero es negativo")
	} else if numero < 10 {
		fmt.Println("El numero solo tiene un digito")
	} else {
		fmt.Println("Es un numero mayor a 9")
	}

}
