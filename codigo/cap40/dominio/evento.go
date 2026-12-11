package dominio

import "time"

type PagamentoConfirmado struct {
	PedidoID int
	Valor    Valor
	DataHora time.Time
}
