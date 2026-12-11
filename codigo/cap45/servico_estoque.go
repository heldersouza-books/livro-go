package main

import "fmt"

type ServicoEstoque struct{}

func (s *ServicoEstoque) Reservar(
	pedidoID int, produto string,
	quantidade int) error {
	fmt.Printf("[estoque] reservando %d de %s "+
		"para pedido %d\n",
		quantidade, produto, pedidoID)
	// simular sucesso
	return nil
}

func (s *ServicoEstoque) Liberar(
	pedidoID int, produto string,
	quantidade int) error {
	fmt.Printf("[estoque] liberando %d de %s "+
		"para pedido %d\n",
		quantidade, produto, pedidoID)
	return nil
}
