// Pacote main: ponto de entrada do binário.
package main

import (
	"fmt"

	"exemplo/catalogo/internal/catalogo"
	"exemplo/catalogo/internal/loja"
)

func main() {
	cat := catalogo.NovoCatalogo()

	cat.Adicionar(loja.NovoProduto("Teclado", 199.90))
	cat.Adicionar(loja.NovoProduto("Mouse", 89.90))
	cat.Adicionar(loja.NovoProduto("Monitor", 899.00))

	fmt.Println("Catalogo de produtos:")
	for _, p := range cat.Listar() {
		fmt.Printf("- %s: R$ %.2f\n", p.Nome(), p.Preco())
	}

	busca := cat.Buscar("Mouse")
	if busca != nil {
		fmt.Printf("Encontrado: %s por R$ %.2f\n",
			busca.Nome(), busca.Preco())
	}
}
