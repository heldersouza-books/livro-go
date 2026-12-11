package main

import (
	"fmt"

	"exemplo/codegen/modelo"
)

func main() {
	u := modelo.Usuario{Nome: "Ana", Email: "ana@ex.com"}
	fmt.Println(u.String())
}
