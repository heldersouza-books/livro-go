package main

import (
	"errors"
	"os"
	"strings"
	"testing"
)

// capturaSaida executa f com o stdout
// redirecionado para um pipe e devolve o
// texto impresso.
func capturaSaida(f func()) string {
	antigo := os.Stdout
	leitura, escrita, err := os.Pipe()
	if err != nil {
		panic(err)
	}
	os.Stdout = escrita
	f()
	escrita.Close()
	os.Stdout = antigo
	saida := make([]byte, 0, 1024)
	buf := make([]byte, 256)
	for {
		n, err := leitura.Read(buf)
		saida = append(saida, buf[:n]...)
		if err != nil {
			break
		}
	}
	return string(saida)
}

func TestExecutarSagaSucesso(t *testing.T) {
	o := NovoOrquestrador()
	saga, err := o.ExecutarSaga(1, "Ana",
		199.90, "Teclado", 1)
	if err != nil {
		t.Fatal(err)
	}
	if saga.Estado != "concluída" {
		t.Fatalf("estado = %q, esperado "+
			"concluída", saga.Estado)
	}
	if saga.EtapaAtual != "" {
		t.Fatalf("etapa = %q, esperado vazio",
			saga.EtapaAtual)
	}
}

func TestExecutarSagaFalhaPagamento(t *testing.T) {
	o := NovoOrquestrador()
	var saga *Saga
	var err error
	saida := capturaSaida(func() {
		saga, err = o.ExecutarSaga(2, "Bruno",
			5000.00, "Monitor", 1)
	})
	if err != nil {
		t.Fatal(err)
	}
	if saga.Estado != "compensada" {
		t.Fatalf("estado = %q, esperado "+
			"compensada", saga.Estado)
	}
	if saga.EtapaAtual != "" {
		t.Fatalf("etapa = %q, esperado vazio",
			saga.EtapaAtual)
	}
	if !strings.Contains(saga.Erro,
		"pagamento recusado") {
		t.Fatalf("erro = %q, esperado "+
			"pagamento recusado", saga.Erro)
	}
	// A compensação libera o estoque real
	// (1 Monitor) e não cancela um pedido
	// que nunca foi criado.
	if !strings.Contains(saida,
		"liberando 1 de Monitor para pedido 2") {
		t.Fatalf("saída sem liberação real: %q",
			saida)
	}
	for _, proibido := range []string{
		"liberando 0 de produto",
		"cancelando pedido 2",
		"reembolsando 0.00",
	} {
		if strings.Contains(saida, proibido) {
			t.Fatalf("saída com %q: %q",
				proibido, saida)
		}
	}
}

func TestCompensarFalhaEstoque(t *testing.T) {
	o := NovoOrquestrador()
	saga := &Saga{ID: 3, Estado: "em_andamento",
		EtapaAtual: "reservar_estoque"}
	var err error
	saida := capturaSaida(func() {
		_, err = o.compensar(saga,
			"reservar_estoque",
			errors.New("sem estoque"),
			100, "Teclado", 1)
	})
	if err != nil {
		t.Fatal(err)
	}
	if saga.Estado != "compensada" {
		t.Fatalf("estado = %q, esperado "+
			"compensada", saga.Estado)
	}
	// Nenhuma etapa foi concluída: não há
	// nada para compensar.
	if saida != "" {
		t.Fatalf("saída = %q, esperado vazio",
			saida)
	}
}

func TestCompensarFalhaConfirmarPedido(
	t *testing.T) {
	o := NovoOrquestrador()
	saga := &Saga{ID: 4, Estado: "em_andamento",
		EtapaAtual: "confirmar_pedido"}
	var err error
	saida := capturaSaida(func() {
		_, err = o.compensar(saga,
			"confirmar_pedido",
			errors.New("falha ao criar pedido"),
			199.90, "Teclado", 1)
	})
	if err != nil {
		t.Fatal(err)
	}
	if saga.Estado != "compensada" {
		t.Fatalf("estado = %q, esperado "+
			"compensada", saga.Estado)
	}
	// Reembolsa o valor real e libera o
	// estoque real; o pedido não foi criado,
	// então não há cancelamento.
	if !strings.Contains(saida,
		"reembolsando 199.90 do pedido 4") {
		t.Fatalf("saída sem reembolso real: %q",
			saida)
	}
	if !strings.Contains(saida,
		"liberando 1 de Teclado para pedido 4") {
		t.Fatalf("saída sem liberação real: %q",
			saida)
	}
	if strings.Contains(saida, "cancelando") {
		t.Fatalf("saída com cancelamento "+
			"indevido: %q", saida)
	}
}
