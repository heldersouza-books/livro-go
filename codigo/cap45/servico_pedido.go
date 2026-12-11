package main

import "fmt"

type ServicoPedido struct{}

func (s *ServicoPedido) Criar(
	pedidoID int, cliente string,
	valor float64) error {
	fmt.Printf("[pedido] criando pedido %d "+
		"para %s (%.2f)\n",
		pedidoID, cliente, valor)
	return nil
}

func (s *ServicoPedido) Cancelar(
	pedidoID int) error {
	fmt.Printf("[pedido] cancelando pedido %d\n",
		pedidoID)
	return nil
}
