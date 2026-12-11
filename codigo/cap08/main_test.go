package main

import "testing"

func TestValorTotal(t *testing.T) {
	p := Produto{Codigo: "P001", Nome: "Teclado",
		Preco: 199.90, Estoque: 10}
	if got := p.ValorTotal(); got != 1999.00 {
		t.Errorf("ValorTotal() = %.2f; want 1999.00", got)
	}
}

func TestVender(t *testing.T) {
	p := Produto{Codigo: "P001", Nome: "Teclado",
		Preco: 199.90, Estoque: 10}
	if err := p.Vender(3); err != nil {
		t.Fatalf("Vender(3) = %v; want nil", err)
	}
	if p.Estoque != 7 {
		t.Errorf("Estoque = %d; want 7", p.Estoque)
	}
	if err := p.Vender(8); err == nil {
		t.Error("Vender(8) = nil; want erro")
	}
	if err := p.Vender(0); err == nil {
		t.Error("Vender(0) = nil; want erro")
	}
	if err := p.Vender(-1); err == nil {
		t.Error("Vender(-1) = nil; want erro")
	}
	if p.Estoque != 7 {
		t.Errorf("Estoque = %d; want 7", p.Estoque)
	}
}

func TestRepor(t *testing.T) {
	p := Produto{Codigo: "P002", Nome: "Mouse",
		Preco: 89.90, Estoque: 25}
	p.Repor(5)
	if p.Estoque != 30 {
		t.Errorf("Estoque = %d; want 30", p.Estoque)
	}
}

func TestCadastroFindPtr(t *testing.T) {
	c := &Cadastro{}
	c.Add(Produto{Codigo: "P001", Nome: "Teclado",
		Preco: 199.90, Estoque: 10})
	p := c.FindPtr("P001")
	if p == nil {
		t.Fatal("FindPtr(P001) = nil; want produto")
	}
	p.Repor(2)
	if got, _ := c.Find("P001"); got.Estoque != 12 {
		t.Errorf("Estoque = %d; want 12", got.Estoque)
	}
	if c.FindPtr("P999") != nil {
		t.Error("FindPtr(P999) != nil; want nil")
	}
}
