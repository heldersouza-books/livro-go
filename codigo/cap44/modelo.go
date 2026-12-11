package main

import "time"

type Pedido struct {
	ID      int
	Cliente string
	Valor   float64
	Status  string
}

type EventoOutbox struct {
	ID          int
	Tipo        string
	Payload     []byte
	PublicadoEm *time.Time
	CriadoEm    time.Time
}
