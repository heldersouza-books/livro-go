package catalogo

import (
	"testing"

	"exemplo/catalogo/internal/loja"
)

func TestAdicionarListar(t *testing.T) {
	c := NovoCatalogo()
	c.Adicionar(loja.NovoProduto("Teclado", 199.90))
	c.Adicionar(loja.NovoProduto("Mouse", 89.90))
	if got := len(c.Listar()); got != 2 {
		t.Fatalf("len(Listar()) = %d; quero 2", got)
	}
	// Alterar o slice devolvido não pode afetar o catálogo.
	c.Listar()[0] = nil
	if got := c.Listar()[0]; got == nil {
		t.Error("Listar() devolveu o slice interno")
	}
}

func TestBuscar(t *testing.T) {
	c := NovoCatalogo()
	c.Adicionar(loja.NovoProduto("Mouse", 89.90))
	if got := c.Buscar("Mouse"); got == nil {
		t.Error("Buscar(\"Mouse\") = nil; quero o produto")
	}
	if got := c.Buscar("Teclado"); got != nil {
		t.Errorf("Buscar(\"Teclado\") = %v; quero nil", got)
	}
}
