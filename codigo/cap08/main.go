package main

import (
	"fmt"
	"os"
	"strconv"
)

type Produto struct {
	Codigo  string  `json:"codigo"`
	Nome    string  `json:"nome"`
	Preco   float64 `json:"preco"`
	Estoque int     `json:"estoque"`
}

func (p Produto) ValorTotal() float64 {
	return p.Preco * float64(p.Estoque)
}

func (p *Produto) Repor(qtd int) {
	p.Estoque += qtd
}

func (p *Produto) Vender(qtd int) error {
	if qtd <= 0 {
		return fmt.Errorf("quantidade deve ser positiva: %d", qtd)
	}
	if qtd > p.Estoque {
		return fmt.Errorf(
			"estoque insuficiente: tem %d, pediu %d",
			p.Estoque, qtd)
	}
	p.Estoque -= qtd
	return nil
}

type Cadastro struct {
	produtos []Produto
}

func (c *Cadastro) Add(p Produto) {
	c.produtos = append(c.produtos, p)
}

func (c *Cadastro) Find(codigo string) (Produto, bool) {
	for _, p := range c.produtos {
		if p.Codigo == codigo {
			return p, true
		}
	}
	return Produto{}, false
}

func (c *Cadastro) FindPtr(codigo string) *Produto {
	for i := range c.produtos {
		if c.produtos[i].Codigo == codigo {
			return &c.produtos[i]
		}
	}
	return nil
}

func (c Cadastro) List() {
	for _, p := range c.produtos {
		fmt.Printf("%s  %-20s  R$%8.2f  estoque=%d  "+
			"total=R$%.2f\n",
			p.Codigo, p.Nome, p.Preco,
			p.Estoque, p.ValorTotal())
	}
}

func main() {
	c := &Cadastro{}
	// seed
	c.Add(Produto{
		Codigo: "P001", Nome: "Teclado",
		Preco: 199.90, Estoque: 10,
	})
	c.Add(Produto{
		Codigo: "P002", Nome: "Mouse",
		Preco: 89.90, Estoque: 25,
	})

	if len(os.Args) < 2 {
		fmt.Println("uso: add|list|find|sell|restock")
		return
	}
	switch os.Args[1] {
	case "list":
		c.List()
	case "find":
		if len(os.Args) < 3 {
			fmt.Println("falta codigo")
			return
		}
		if p, ok := c.Find(os.Args[2]); ok {
			fmt.Printf("%+v\n", p)
		} else {
			fmt.Println("nao encontrado")
		}
	case "add":
		if len(os.Args) < 6 {
			fmt.Println("uso: add CODIGO NOME PRECO ESTOQUE")
			return
		}
		preco, err := strconv.ParseFloat(os.Args[4], 64)
		if err != nil {
			fmt.Println("preco invalido:", err)
			return
		}
		est, err := strconv.Atoi(os.Args[5])
		if err != nil {
			fmt.Println("estoque invalido:", err)
			return
		}
		c.Add(Produto{
			Codigo: os.Args[2], Nome: os.Args[3],
			Preco: preco, Estoque: est,
		})
		fmt.Println("adicionado")
	case "sell":
		if len(os.Args) < 4 {
			fmt.Println("uso: sell CODIGO QTD")
			return
		}
		qtd, err := strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("quantidade invalida:", err)
			return
		}
		if p := c.FindPtr(os.Args[2]); p != nil {
			if err := p.Vender(qtd); err != nil {
				fmt.Println("erro:", err)
			} else {
				fmt.Println("venda ok")
			}
		} else {
			fmt.Println("nao encontrado")
		}
	case "restock":
		if len(os.Args) < 4 {
			fmt.Println("uso: restock CODIGO QTD")
			return
		}
		qtd, err := strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("quantidade invalida:", err)
			return
		}
		if qtd <= 0 {
			fmt.Println("quantidade deve ser positiva")
			return
		}
		if p := c.FindPtr(os.Args[2]); p != nil {
			p.Repor(qtd)
			fmt.Println("reposto")
		} else {
			fmt.Println("nao encontrado")
		}
	default:
		fmt.Println("uso: add|list|find|sell|restock")
	}
}
