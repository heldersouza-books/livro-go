package main

import (
	"context"
	"testing"

	"example.com/precos/precospb"
)

func TestConsultarTeclado(t *testing.T) {
	s := &servidor{}
	resp, err := s.Consultar(context.Background(),
		&precospb.ConsultaPreco{Produto: "teclado"})
	if err != nil {
		t.Fatalf("consultar: %v", err)
	}
	if resp.Valor != 199.90 {
		t.Fatalf("valor = %v", resp.Valor)
	}
	if resp.Moeda != "BRL" {
		t.Fatalf("moeda = %q", resp.Moeda)
	}
}

func TestConsultarMouse(t *testing.T) {
	s := &servidor{}
	resp, err := s.Consultar(context.Background(),
		&precospb.ConsultaPreco{Produto: "mouse"})
	if err != nil {
		t.Fatalf("consultar: %v", err)
	}
	if resp.Valor != 89.90 {
		t.Fatalf("valor = %v", resp.Valor)
	}
}

func TestConsultarDesconhecido(t *testing.T) {
	s := &servidor{}
	resp, err := s.Consultar(context.Background(),
		&precospb.ConsultaPreco{Produto: "monitor"})
	if err != nil {
		t.Fatalf("consultar: %v", err)
	}
	if resp.Valor != 199.90 {
		t.Fatalf("valor = %v", resp.Valor)
	}
}
