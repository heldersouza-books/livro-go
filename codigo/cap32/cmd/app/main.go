package main

import (
	"fmt"

	"exemplo/reflectvalidator"
)

type Usuario struct {
	Nome  string `validate:"required"`
	Email string `validate:"required"`
}

func main() {
	v := reflectvalidator.NovoValidador()

	u1 := Usuario{Nome: "Ana", Email: "ana@ex.com"}
	if errs := v.Validar(u1); len(errs) > 0 {
		fmt.Println("u1 invalido:", errs)
	} else {
		fmt.Println("u1 valido")
	}

	u2 := Usuario{Nome: "", Email: "bruno@ex.com"}
	if errs := v.Validar(u2); len(errs) > 0 {
		fmt.Println("u2 invalido:", errs)
	} else {
		fmt.Println("u2 valido")
	}
}
