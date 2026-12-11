package main

type Pedido struct {
	ID      int
	Cliente string
	Valor   float64
	Status  string
}

type Pagamento struct {
	ID       int
	PedidoID int
	Valor    float64
	Status   string
}

type Estoque struct {
	ID         int
	Produto    string
	Quantidade int
	Status     string
}

type Saga struct {
	ID     int
	Estado string
	// iniciada, em_andamento, concluída,
	// compensando, compensada, falhou
	EtapaAtual string
	Erro       string
}
