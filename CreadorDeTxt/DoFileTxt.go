package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Probando variables de entorno")
	variableHome := os.Getenv("HOME")
	if variableHome == "" {
		fmt.Println("Variable enviroment is empty")
	} else {
		fmt.Println("The enviroment value is: ", variableHome)
	}
	fmt.Println("Now i go to create txt file into folder specific")

	file, err := os.Create("newFile.txt")
	if err != nil {
		fmt.Println("Error creating the file. details:", err)
		return
	}
	defer file.Close()
	fmt.Println("The file was created ")

}
