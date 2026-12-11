package casouso

import (
	"errors"
	"testing"

	"exemplo/ddd/adaptador/repositorio"
	"exemplo/ddd/dominio"
)

func novoPedido(
	t *testing.T,
	repo *repositorio.RepositorioMemoria,
	status string,
) dominio.Pedido {
	t.Helper()
	pedido := dominio.Pedido{
		Status:  status,
		Cliente: "Ana",
		Itens: []dominio.ItemPedido{
			{Produto: "Teclado", Quantidade: 1, Preco: 199.90},
		},
	}
	salvo, err := repo.Salvar(pedido)
	if err != nil {
		t.Fatalf("erro ao salvar pedido: %v", err)
	}
	return salvo
}

func TestProcessarPagamentoSucesso(t *testing.T) {
	repo := repositorio.Novo()
	eventos := make(chan dominio.PagamentoConfirmado, 1)
	pedido := novoPedido(t, repo, "novo")
	processar := ProcessarPagamento{
		Repositorio: repo,
		Eventos:     eventos,
	}
	if err := processar.Executar(
		pedido.ID, pedido.Total(),
	); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	evento := <-eventos
	if evento.PedidoID != pedido.ID {
		t.Errorf("evento pedido %d, esperado %d",
			evento.PedidoID, pedido.ID)
	}
	if evento.Valor != 199.90 {
		t.Errorf("evento valor %s, esperado 199.90", evento.Valor)
	}
	pago, ok := repo.Buscar(pedido.ID)
	if !ok || pago.Status != "pago" {
		t.Errorf("pedido apos pagamento: status %q,"+
			" esperado \"pago\"", pago.Status)
	}
}

func TestProcessarPagamentoSemCanalDeEventos(t *testing.T) {
	repo := repositorio.Novo()
	pedido := novoPedido(t, repo, "novo")
	// Sem canal de eventos: nao pode travar.
	processar := ProcessarPagamento{Repositorio: repo}
	if err := processar.Executar(
		pedido.ID, pedido.Total(),
	); err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
}

func TestProcessarPagamentoPedidoInexistente(t *testing.T) {
	repo := repositorio.Novo()
	processar := ProcessarPagamento{Repositorio: repo}
	err := processar.Executar(999, 100)
	if !errors.Is(err, dominio.ErrPedidoNaoEncontrado) {
		t.Fatalf("erro %v, esperado ErrPedidoNaoEncontrado", err)
	}
}

func TestProcessarPagamentoJaPago(t *testing.T) {
	repo := repositorio.Novo()
	pedido := novoPedido(t, repo, "pago")
	processar := ProcessarPagamento{Repositorio: repo}
	err := processar.Executar(pedido.ID, pedido.Total())
	if !errors.Is(err, dominio.ErrPedidoJaPago) {
		t.Fatalf("erro %v, esperado ErrPedidoJaPago", err)
	}
}

func TestProcessarPagamentoCancelado(t *testing.T) {
	repo := repositorio.Novo()
	pedido := novoPedido(t, repo, "cancelado")
	processar := ProcessarPagamento{Repositorio: repo}
	err := processar.Executar(pedido.ID, pedido.Total())
	if !errors.Is(err, dominio.ErrPedidoNaoPodeSerPago) {
		t.Fatalf("erro %v, esperado ErrPedidoNaoPodeSerPago", err)
	}
}
