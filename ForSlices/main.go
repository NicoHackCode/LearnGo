package main

import "fmt"

func main() {
	sliceFruits := make([]string, 8)
	sliceFruits[0] = "Manzana"
	sliceFruits[1] = "Pera"
	sliceFruits[2] = "Banano"
	sliceFruits[3] = "Kiwi"
	sliceFruits[4] = "Sandia"
	sliceFruits[5] = "Mango"
	sliceFruits[6] = "Mango1"
	sliceFruits[7] = "Mango2"

	fmt.Println("Las frutas son:")
	fmt.Println(sliceFruits)
	fmt.Println("Tamnio del slice")
	fmt.Println(len(sliceFruits))
	fmt.Println("Capacity")
	fmt.Println(cap(sliceFruits))

	otroSlice := make([]string, 2)
	otroSlice = append(otroSlice, "Nico")
	otroSlice = append(otroSlice, "Liz")
	otroSlice = append(otroSlice, "Grecia")
	fmt.Println("El tamanio del otroSlice es de: ", len(otroSlice))
	fmt.Println("El capacity del otroSlice es de: ", cap(otroSlice))
	fmt.Println("")

}
