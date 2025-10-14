package main

import (
	"fmt"
	"time"
)

func main() {
	menuOptionBar := 7

	switch menuOptionBar {
	case 1:
		fmt.Println("Carne y ensalada", menuOptionBar)

	case 2:
		fmt.Println("Sopa", menuOptionBar)

	case 3:
		fmt.Println("Pasta", menuOptionBar)
	default:
		fmt.Println("Arroz con huevo", menuOptionBar)
	}

	fechaActual := time.Now()
	fmt.Println(fechaActual)
	horaActual := fechaActual.Hour()
	fmt.Println(horaActual)

}
