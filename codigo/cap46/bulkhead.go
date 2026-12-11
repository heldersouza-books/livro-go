package main

import "errors"

type Bulkhead struct {
	semaforo chan struct{}
}

func NovoBulkhead(capacidade int) *Bulkhead {
	return &Bulkhead{
		semaforo: make(chan struct{}, capacidade),
	}
}

func (b *Bulkhead) Acquirir() error {
	select {
	case b.semaforo <- struct{}{}:
		return nil
	default:
		return errors.New("bulkhead cheio")
	}
}

func (b *Bulkhead) Liberar() {
	<-b.semaforo
}
