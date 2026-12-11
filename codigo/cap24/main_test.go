package main

import (
	"io"
	"os"
	"testing"
)

func TestCalcular(t *testing.T) {
	casos := []struct {
		nome     string
		a, b     float64
		op       string
		esperado float64
	}{
		{"soma", 10, 5, "+", 15},
		{"subtracao", 10, 5, "-", 5},
		{"multiplicacao", 10, 5, "*", 50},
	}
	for _, c := range casos {
		resultado, err := calcular(c.a, c.b, c.op)
		if err != nil {
			t.Fatalf("%s: erro inesperado: %v", c.nome, err)
		}
		if resultado != c.esperado {
			t.Fatalf("%s: resultado = %v", c.nome, resultado)
		}
	}
}

func TestCalcularOperacaoDesconhecida(t *testing.T) {
	if _, err := calcular(10, 5, "/"); err == nil {
		t.Fatal("operacao desconhecida aceita")
	}
}

func TestRunVersion(t *testing.T) {
	antiga := os.Stdout
	leitor, escritor, err := os.Pipe()
	if err != nil {
		t.Fatalf("criar pipe: %v", err)
	}
	os.Stdout = escritor
	runVersion()
	escritor.Close()
	os.Stdout = antiga
	saida, err := io.ReadAll(leitor)
	if err != nil {
		t.Fatalf("ler saida: %v", err)
	}
	if string(saida) != "ops v1.0.0\n" {
		t.Fatalf("saida = %q", string(saida))
	}
}
