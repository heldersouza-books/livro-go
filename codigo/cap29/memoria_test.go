package main

import "testing"

func TestProcessarPedido(t *testing.T) {
	saida := ProcessarPedido(1000)
	if len(saida) != 4000 {
		t.Fatalf("tamanho = %d", len(saida))
	}
	if saida != ProcessarPedidoRapido(1000) {
		t.Fatal("saidas divergentes")
	}
}

func TestProcessarPedidoRapido(t *testing.T) {
	saida := ProcessarPedidoRapido(1000)
	if len(saida) != 4000 {
		t.Fatalf("tamanho = %d", len(saida))
	}
}

func BenchmarkProcessarPedido(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ProcessarPedido(1000)
	}
}

func BenchmarkProcessarPedidoRapido(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ProcessarPedidoRapido(1000)
	}
}
