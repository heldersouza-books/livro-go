package main

import "fmt"

type ServicoPagamento struct{}

func (s *ServicoPagamento) Cobrar(
	pedidoID int, valor float64) error {
	fmt.Printf("[pagamento] cobrando %.2f "+
		"do pedido %d\n", valor, pedidoID)
	// simular sucesso ou falha baseado no valor
	if valor > 1000 {
		return fmt.Errorf("pagamento recusado: " +
			"valor excede limite")
	}
	return nil
}

func (s *ServicoPagamento) Reembolsar(
	pedidoID int, valor float64) error {
	fmt.Printf("[pagamento] reembolsando %.2f "+
		"do pedido %d\n", valor, pedidoID)
	return nil
}
