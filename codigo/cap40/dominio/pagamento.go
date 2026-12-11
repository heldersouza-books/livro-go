package dominio

import "time"

type Pagamento struct {
	ID         int
	PedidoID   int
	Valor      Valor
	DataHora   time.Time
	Confirmado bool
}

func (p *Pagamento) Confirmar() {
	p.Confirmado = true
	p.DataHora = time.Now()
}
