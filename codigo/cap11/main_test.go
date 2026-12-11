package main

import (
	"errors"
	"testing"
)

func TestPagarSaldoInsuficiente(t *testing.T) {
	c := &Conta{Titular: "Ana", Saldo: 500}
	err := Pagar(c, 700)
	if !errors.Is(err, ErrSaldoInsuficiente) {
		t.Fatalf("Pagar(700) = %v; quero ErrSaldoInsuficiente", err)
	}
	if c.Saldo != 500 {
		t.Errorf("saldo = %.2f; quero 500.00", c.Saldo)
	}
}

func TestPagarAcimaDoLimite(t *testing.T) {
	c := &Conta{Titular: "Ana", Saldo: 20000}
	err := Pagar(c, 15000)
	if !errors.Is(err, ErrPagamentoRejeitado) {
		t.Fatalf("Pagar(15000) = %v; quero ErrPagamentoRejeitado", err)
	}
}

func TestPagarValorInvalido(t *testing.T) {
	c := &Conta{Titular: "Ana", Saldo: 500}
	if err := Pagar(c, 0); err == nil {
		t.Error("Pagar(0) = nil; quero erro")
	}
	if err := Pagar(c, -10); err == nil {
		t.Error("Pagar(-10) = nil; quero erro")
	}
}

func TestPagarSucesso(t *testing.T) {
	c := &Conta{Titular: "Ana", Saldo: 500}
	if err := Pagar(c, 200); err != nil {
		t.Fatalf("Pagar(200) = %v; quero nil", err)
	}
	if c.Saldo != 300 {
		t.Errorf("saldo = %.2f; quero 300.00", c.Saldo)
	}
}
