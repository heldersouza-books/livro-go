package casouso

import (
	"exemplo/ddd/dominio"
)

type ProcessarPagamento struct {
	Repositorio dominio.Repositorio
	Eventos     chan<- dominio.PagamentoConfirmado
}

func (p ProcessarPagamento) Executar(
	pedidoID int,
	valorPagamento dominio.Valor,
) error {
	pedido, ok := p.Repositorio.Buscar(pedidoID)
	if !ok {
		return dominio.ErrPedidoNaoEncontrado
	}
	if pedido.Status == "pago" {
		return dominio.ErrPedidoJaPago
	}
	if !pedido.PodePagar() {
		return dominio.ErrPedidoNaoPodeSerPago
	}

	pagamento := dominio.Pagamento{
		PedidoID: pedidoID,
		Valor:    valorPagamento,
	}
	pagamento.Confirmar()
	pedido.Pagamento = &pagamento
	pedido.Status = "pago"

	if _, err := p.Repositorio.Salvar(pedido); err != nil {
		return err
	}

	if p.Eventos != nil {
		p.Eventos <- dominio.PagamentoConfirmado{
			PedidoID: pedidoID,
			Valor:    valorPagamento,
			DataHora: pagamento.DataHora,
		}
	}
	return nil
}
