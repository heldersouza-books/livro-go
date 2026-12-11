package main

import (
	"fmt"
	"time"
)

func main() {
	precos := NovoCache[string, int]()
	precos.Set("teclado", 199, time.Minute)
	precos.Set("mouse", 89, time.Minute)

	if v, ok := precos.Get("teclado"); ok {
		fmt.Printf("teclado: %d\n", v)
	}
	stillThere := false
	if _, ok := precos.Get("mouse"); ok {
		stillThere = true
	}
	fmt.Printf("mouse ainda esta no cache? %v\n", stillThere)

	erros := NovoCache[int, string]()
	erros.Set(404, "nao encontrado", time.Minute)
	if v, ok := erros.Get(404); ok {
		fmt.Printf("404: %s\n", v)
	}

	precos.LimparExpirados()
	fmt.Println("limpeza feita")
}
