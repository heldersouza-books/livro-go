package loja

import "testing"

func TestNovoProduto(t *testing.T) {
	p := NovoProduto("Teclado", 199.90)
	if p.Nome() != "Teclado" {
		t.Errorf("Nome() = %q; quero %q", p.Nome(), "Teclado")
	}
	if p.Preco() != 199.90 {
		t.Errorf("Preco() = %.2f; quero 199.90", p.Preco())
	}
}
