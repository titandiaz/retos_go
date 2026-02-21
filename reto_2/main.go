package main

import "fmt"

const PI float64 = 3.14159
const (
	Domingo = iota
	Lunes
	Martes
	Miercoles
	Jueves
	Viernes
	Sabado
)

const (
	S = iota + 1
	M
	L
	XL
)

func main() {
	radio := 5
	area := PI * float64(radio) * float64(radio)

	fmt.Printf("PI: %f\n", PI)
	fmt.Printf("Miércoles: %d\n", Miercoles)
	fmt.Printf("Área: %.2f\n", area)
	fmt.Printf("Tipo: %T\n", area)

}

// invalid operation: PI * radio (mismatched types float64 and int)
