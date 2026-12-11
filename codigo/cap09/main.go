package main

import (
	"fmt"
	"os"
)

type Item struct {
	Nome  string
	Preco float64
	Qtd   int
}

type Carrinho struct {
	Itens []Item
}

func (c *Carrinho) Add(nome string,
	preco float64, qtd int) {
	c.Itens = append(c.Itens,
		Item{Nome: nome, Preco: preco, Qtd: qtd})
}

func (c *Carrinho) Total() float64 {
	var t float64
	for _, it := range c.Itens {
		t += it.Preco * float64(it.Qtd)
	}
	return t
}

func (c *Carrinho) Remove(nome string) bool {
	for i, it := range c.Itens {
		if it.Nome == nome {
			c.Itens = append(c.Itens[:i], c.Itens[i+1:]...)
			return true
		}
	}
	return false
}

func DobrarQtd(it *Item) {
	it.Qtd *= 2
}

func main() {
	c := &Carrinho{}
	c.Add("Teclado", 199.90, 1)
	c.Add("Mouse", 89.90, 2)

	if len(os.Args) < 2 {
		fmt.Println("uso: list|total|remove NOME|" +
			"double NOME")
		return
	}
	switch os.Args[1] {
	case "list":
		for _, it := range c.Itens {
			fmt.Printf("%s x%d = R$%.2f\n",
				it.Nome, it.Qtd,
				it.Preco*float64(it.Qtd))
		}
	case "total":
		fmt.Printf("Total: R$%.2f\n", c.Total())
	case "remove":
		if len(os.Args) < 3 {
			fmt.Println("falta nome")
			return
		}
		if c.Remove(os.Args[2]) {
			fmt.Println("removido")
		} else {
			fmt.Println("nao encontrado")
		}
	case "double":
		if len(os.Args) < 3 {
			fmt.Println("falta nome")
			return
		}
		for i := range c.Itens {
			if c.Itens[i].Nome == os.Args[2] {
				DobrarQtd(&c.Itens[i])
				fmt.Println("duplicado")
				return
			}
		}
		fmt.Println("nao encontrado")
	default:
		fmt.Println("uso: list|total|remove NOME|double NOME")
	}
}
