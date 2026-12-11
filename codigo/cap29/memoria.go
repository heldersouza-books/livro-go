package main

import "strings"

// ProcessarPedido concatena com + (muitas alocacoes).
func ProcessarPedido(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += "item"
	}
	return s
}

// ProcessarPedidoRapido usa Builder: poucas alocacoes.
func ProcessarPedidoRapido(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("item")
	}
	return b.String()
}
