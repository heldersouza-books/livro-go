package main

import (
	"math"
	"testing"
)

func TestTotal(t *testing.T) {
	c := &Carrinho{}
	c.Add("Teclado", 199.90, 1)
	c.Add("Mouse", 89.90, 2)
	if got := c.Total(); math.Abs(got-379.70) > 0.001 {
		t.Errorf("Total() = %.2f; want 379.70", got)
	}
}

func TestRemove(t *testing.T) {
	c := &Carrinho{}
	c.Add("Teclado", 199.90, 1)
	c.Add("Mouse", 89.90, 2)
	if !c.Remove("Mouse") {
		t.Fatal("Remove(Mouse) = false; want true")
	}
	if got := c.Total(); math.Abs(got-199.90) > 0.001 {
		t.Errorf("Total() = %.2f; want 199.90", got)
	}
	if c.Remove("Mouse") {
		t.Error("Remove(Mouse) = true; want false")
	}
}

func TestDobrarQtd(t *testing.T) {
	c := &Carrinho{}
	c.Add("Teclado", 199.90, 1)
	DobrarQtd(&c.Itens[0])
	if c.Itens[0].Qtd != 2 {
		t.Errorf("Qtd = %d; want 2", c.Itens[0].Qtd)
	}
	if got := c.Total(); math.Abs(got-399.80) > 0.001 {
		t.Errorf("Total() = %.2f; want 399.80", got)
	}
}
