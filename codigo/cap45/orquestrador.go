package main

type Orquestrador struct {
	estoque   *ServicoEstoque
	pagamento *ServicoPagamento
	pedido    *ServicoPedido
}

func NovoOrquestrador() *Orquestrador {
	return &Orquestrador{
		estoque:   &ServicoEstoque{},
		pagamento: &ServicoPagamento{},
		pedido:    &ServicoPedido{},
	}
}

func (o *Orquestrador) ExecutarSaga(
	pedidoID int, cliente string, valor float64,
	produto string, quantidade int) (*Saga, error) {
	saga := &Saga{
		ID:         pedidoID,
		Estado:     "iniciada",
		EtapaAtual: "",
	}

	// etapa 1: reservar estoque
	saga.Estado = "em_andamento"
	saga.EtapaAtual = "reservar_estoque"
	if err := o.estoque.Reservar(
		pedidoID, produto, quantidade); err != nil {
		return o.compensar(saga,
			"reservar_estoque", err,
			valor, produto, quantidade)
	}

	// etapa 2: processar pagamento
	saga.EtapaAtual = "processar_pagamento"
	if err := o.pagamento.Cobrar(
		pedidoID, valor); err != nil {
		return o.compensar(saga,
			"processar_pagamento", err,
			valor, produto, quantidade)
	}

	// etapa 3: confirmar pedido
	saga.EtapaAtual = "confirmar_pedido"
	if err := o.pedido.Criar(
		pedidoID, cliente, valor); err != nil {
		return o.compensar(saga,
			"confirmar_pedido", err,
			valor, produto, quantidade)
	}

	saga.Estado = "concluída"
	saga.EtapaAtual = ""
	return saga, nil
}

// compensar desfaz só as etapas já concluídas,
// em ordem reversa, com os valores reais da
// saga. O pedido só é criado na etapa 3: se
// ela falhou, não há pedido para cancelar; se
// a etapa 1 falhou, não há nada para compensar.
func (o *Orquestrador) compensar(
	saga *Saga, etapaFalhou string, err error,
	valor float64, produto string,
	quantidade int) (*Saga, error) {
	saga.Estado = "compensando"
	saga.EtapaAtual = ""
	saga.Erro = err.Error()

	switch etapaFalhou {
	case "confirmar_pedido":
		// Etapas 1 e 2 concluídas: reembolsar
		// o pagamento e liberar o estoque.
		if err := o.pagamento.Reembolsar(
			saga.ID, valor); err != nil {
			saga.Estado = "falhou"
			return saga, err
		}
		if err := o.estoque.Liberar(saga.ID,
			produto, quantidade); err != nil {
			saga.Estado = "falhou"
			return saga, err
		}
	case "processar_pagamento":
		// Só a etapa 1 foi concluída: liberar
		// o estoque reservado.
		if err := o.estoque.Liberar(saga.ID,
			produto, quantidade); err != nil {
			saga.Estado = "falhou"
			return saga, err
		}
	case "reservar_estoque":
		// Nenhuma etapa foi concluída: não há
		// nada para compensar.
	}

	saga.Estado = "compensada"
	return saga, nil
}
