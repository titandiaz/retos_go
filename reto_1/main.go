package main

import "fmt"

func main() {
	nombre := "Juan"
	edad := 40
	estatura := 1.75
	esMayorDeEdad := edad >= 18

	var genero string

	fmt.Printf("Nombre: %s (tipo: %T), Edad: %d (tipo: %T), Estatura: %.2f (tipo: %T), Es mayor de edad: %t (tipo: %T) \n", nombre, nombre, edad, edad, estatura, estatura, esMayorDeEdad, esMayorDeEdad)
	fmt.Printf("Genero (zero value): %s\n", genero)
}
