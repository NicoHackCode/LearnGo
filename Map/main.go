package main

import "fmt"

func main() {
	mapa := make(map[int]string)
	fmt.Println(mapa)
	mapa[0] = "Nico"
	mapa[1] = "Liz"
	mapa[2] = "Grecia"
	mapa[3] = "Joaco"
	mapa[4] = "Chispas"

	fmt.Println("Ahora el Map tiene esta forma: ", mapa)
	fmt.Println("En la posicion 2 est[a]: ", mapa[2])
	fmt.Println("Tamanio del Map es:  ", len(mapa))
	//Eliminar el dato de un map
	delete(mapa, 4)
	fmt.Println("Como qued[o] el mapa despu[e]s de eliminar un [i]tem")
	fmt.Println(mapa)

	miMapa := make(map[int]string)
	miMapa[35] = "Nico Fl[o]rez"
	miMapa[2] = "Grecia Fl[o]rez"
	miMapa[33] = "Liz Torres"
	miMapa[11] = "Sam Fl[o]rez"
	miMapa[17] = "Chispas"

	fmt.Println("Voy a imprimir el mapa \n", miMapa)
	//Validaci[o]n que un elemento existe en el slice

	valorBuscado, isInMap := miMapa[35]
	fmt.Printf("El personaje con la edad de 35 es: %s y est[a] en el array:  %t \n", valorBuscado, isInMap)

	//Ignorando el valor porque solo necesito sabe si est[a] en el map
	_, isInMap2 := miMapa[2]
	fmt.Printf("Persona con identificador 2 est[a] en el map ?: %t \n", isInMap2)

	//Ahora solo ignoro la confirmaci[o]n si est[a] o no en el map
	valorBuscado3, _ := miMapa[17]
	fmt.Printf("El valor buscado con el c[o]digo 17 corresponde a: %s \n", valorBuscado3)

	//Para borrar todo el contenido de un map se hace as[i]
	clear(miMapa)
	fmt.Println("Valor del mapa despu[e]s de limpiarlo: ", miMapa)

}
