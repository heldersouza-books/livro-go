package main

import (
	"fmt"

	"exemplo/ddd/adaptador/repositorio"
	"exemplo/ddd/casouso"
	"exemplo/ddd/dominio"
)

func main() {
	repo := repositorio.Novo()
	eventos := make(chan dominio.PagamentoConfirmado, 10)

	processar := casouso.ProcessarPagamento{
		Repositorio: repo,
		Eventos:     eventos,
	}

	pedido := dominio.Pedido{
		Status:  "novo",
		Cliente: "Ana",
		Itens: []dominio.ItemPedido{
			{Produto: "Teclado", Quantidade: 1, Preco: 199.90},
		},
	}
	pedidoSalvo, err := repo.Salvar(pedido)
	if err != nil {
		panic(err)
	}

	if err := processar.Executar(
		pedidoSalvo.ID, pedidoSalvo.Total(),
	); err != nil {
		fmt.Println("erro:", err)
		return
	}

	evento := <-eventos
	fmt.Printf("pagamento confirmado: pedido %d, valor %s\n",
		evento.PedidoID, evento.Valor)
}
