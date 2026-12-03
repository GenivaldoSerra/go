package main

import "fmt"

func main() {
	var age int

	fmt.Println("Digite sua idade: ")
	fmt.Scanln(&age)

	if age >= 18 {
		fmt.Printf("Você tem %d anos é maior de idade", age)
	} else {
		fmt.Printf("Você tem %d anos é menor de idade", age)
	}
}