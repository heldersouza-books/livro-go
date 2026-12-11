package main

import "time"

type Pedido struct {
	ID      int
	Cliente string
	Valor   float64
	Status  string
	Criado  time.Time
}
