package main

import "fmt"

func main() {
	//var mySlice []string
	mySlice := make([]string, 5)

	mySlice[0] = "a"
	mySlice[1] = "e"
	mySlice[2] = "i"
	mySlice[3] = "o"
	mySlice[4] = "u"

	fmt.Println("datos", mySlice)
	fmt.Println("dato puntual", mySlice[3])
	fmt.Println("El tamanio del slice es: ", len(mySlice))

	mySlice = append(mySlice, "@")

	fmt.Println("Nuevos valores del slice", mySlice)

	fmt.Println("El nuevo tamanio del slice es: ", len(mySlice))

}
