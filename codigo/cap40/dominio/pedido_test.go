package dominio

import "testing"

func TestTotalComQuantidade(t *testing.T) {
	p := Pedido{Status: "novo", Itens: []ItemPedido{
		{Produto: "Teclado", Quantidade: 2, Preco: 100},
		{Produto: "Mouse", Quantidade: 3, Preco: 50},
	}}
	// 2x100 + 3x50 = 350.
	if total := p.Total(); total != 350 {
		t.Fatalf("total %s, esperado 350.00", total)
	}
}

func TestTotalSemItens(t *testing.T) {
	p := Pedido{Status: "novo"}
	if total := p.Total(); total != 0 {
		t.Fatalf("total %s, esperado 0.00", total)
	}
}

func TestPodePagar(t *testing.T) {
	casos := []struct {
		status   string
		esperado bool
	}{
		{"novo", true},
		{"pendente", true},
		{"pago", false},
		{"cancelado", false},
	}
	for _, tc := range casos {
		p := Pedido{Status: tc.status}
		if p.PodePagar() != tc.esperado {
			t.Errorf("status %q: PodePagar %v, esperado %v",
				tc.status, p.PodePagar(), tc.esperado)
		}
	}
}

func TestValorOperacoes(t *testing.T) {
	v := Valor(100)
	if v.Adicionar(50) != 150 {
		t.Errorf("Adicionar: %s, esperado 150.00",
			v.Adicionar(50))
	}
	if v.Multiplicar(3) != 300 {
		t.Errorf("Multiplicar: %s, esperado 300.00",
			v.Multiplicar(3))
	}
	if v.String() != "100.00" {
		t.Errorf("String: %q, esperado \"100.00\"", v.String())
	}
}

func TestCalcularTaxa(t *testing.T) {
	s := ServicoPagamento{}
	if taxa := s.CalcularTaxa(200, 10); taxa != 20 {
		t.Fatalf("taxa %s, esperado 20.00", taxa)
	}
}
