package main

import (
	"fmt"
)

const (
	ICMSPercentual   = 0.18   // 18%
	IPIPercentual    = 0.10   // 10%
	PISPercentual    = 0.0165 // 1.65%
	COFINSPercentual = 0.076  // 7.6%
)

var (
	freteBasePorKg   = 2.50 // R$ por kg
	freteMinimo      = 15.00
	freteGratisAcima = 299.90
)

type Endereco struct {
	CEP    string
	Cidade string
	Estado string
}

type Produto struct {
	Nome       string
	Preco      float64
	PesoKg     float64
	Quantidade int
}

type Pedido struct {
	Itens   []Produto
	Destino Endereco
}

func calcularSubtotal(p *Pedido) float64 {
	total := 0.0
	for _, item := range p.Itens {
		total += item.Preco * float64(item.Quantidade)
	}
	return total
}

func calcularPesoTotal(p *Pedido) float64 {
	peso := 0.0
	for _, item := range p.Itens {
		peso += item.PesoKg * float64(item.Quantidade)
	}
	return peso
}

func calcularFrete(peso float64,
	subtotal float64) float64 {
	if subtotal >= freteGratisAcima {
		return 0.0
	}
	frete := peso * freteBasePorKg
	if frete < freteMinimo {
		return freteMinimo
	}
	return frete
}

func calcularImpostos(subtotal float64) (
	icms, ipi, pis, cofins, totalImpostos float64) {
	icms = subtotal * ICMSPercentual
	ipi = subtotal * IPIPercentual
	pis = subtotal * PISPercentual
	cofins = subtotal * COFINSPercentual
	totalImpostos = icms + ipi + pis + cofins
	return
}

func main() {
	pedido := Pedido{
		Itens: []Produto{
			{
				Nome:       "Notebook Gamer",
				Preco:      4500.00,
				PesoKg:     2.5,
				Quantidade: 1,
			},
			{
				Nome:       "Mouse Sem Fio",
				Preco:      120.00,
				PesoKg:     0.1,
				Quantidade: 2,
			},
			{
				Nome:       "Teclado Mecânico",
				Preco:      350.00,
				PesoKg:     1.2,
				Quantidade: 1,
			},
		},
		Destino: Endereco{
			CEP:    "01310-100",
			Cidade: "São Paulo",
			Estado: "SP",
		},
	}

	subtotal := calcularSubtotal(&pedido)
	pesoTotal := calcularPesoTotal(&pedido)
	frete := calcularFrete(pesoTotal, subtotal)
	icms, ipi, pis, cofins, totalImpostos :=
		calcularImpostos(subtotal)
	totalGeral := subtotal + frete + totalImpostos

	fmt.Println("=== Calculadora de Frete e " +
		"Impostos (E-commerce) ===")
	fmt.Println()
	fmt.Printf("Destino: %s - %s (%s)\n",
		pedido.Destino.Cidade,
		pedido.Destino.Estado,
		pedido.Destino.CEP)
	fmt.Println()
	fmt.Println("Itens do Pedido:")
	for _, item := range pedido.Itens {
		fmt.Printf("  - %s (Qtd: %d) | R$ %.2f cada | "+
			"Peso: %.2f kg\n",
			item.Nome, item.Quantidade,
			item.Preco, item.PesoKg)
	}
	fmt.Println()
	fmt.Printf("Subtotal (produtos):     R$ %10.2f\n",
		subtotal)
	fmt.Printf("Peso total:              %10.2f kg\n",
		pesoTotal)
	fmt.Printf("Frete:                   R$ %10.2f\n",
		frete)
	fmt.Println("  Impostos:")
	fmt.Printf("    ICMS (%.0f%%):            R$ %10.2f\n",
		ICMSPercentual*100, icms)
	fmt.Printf("    IPI (%.0f%%):             R$ %10.2f\n",
		IPIPercentual*100, ipi)
	fmt.Printf("    PIS (%.2f%%):            R$ %10.2f\n",
		PISPercentual*100, pis)
	fmt.Printf("    COFINS (%.1f%%):          R$ %10.2f\n",
		COFINSPercentual*100, cofins)
	fmt.Printf("  Total de Impostos:     R$ %10.2f\n",
		totalImpostos)
	fmt.Println("------------------------------------------")
	fmt.Printf("TOTAL GERAL:             R$ %10.2f\n",
		totalGeral)
}
