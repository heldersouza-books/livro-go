package main

import "testing"

func TestProcessar(t *testing.T) {
	saida := Processar(1000)
	if len(saida) != 4000 {
		t.Fatalf("tamanho = %d", len(saida))
	}
	if saida != ProcessarRapido(1000) {
		t.Fatal("saidas divergentes")
	}
}

func TestProcessarRapido(t *testing.T) {
	saida := ProcessarRapido(1000)
	if len(saida) != 4000 {
		t.Fatalf("tamanho = %d", len(saida))
	}
}

func BenchmarkProcessar(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Processar(1000)
	}
}

func BenchmarkProcessarRapido(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ProcessarRapido(1000)
	}
}
