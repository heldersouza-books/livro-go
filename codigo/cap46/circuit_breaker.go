package main

import (
	"sync"
	"time"
)

type EstadoCircuit int

const (
	Fechado EstadoCircuit = iota
	Aberto
	MeioAberto
)

type CircuitBreaker struct {
	mu          sync.Mutex
	estado      EstadoCircuit
	falhas      int
	limite      int
	timeout     time.Duration
	ultimaFalha time.Time
}

func NovoCircuitBreaker(limite int,
	timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		estado:  Fechado,
		limite:  limite,
		timeout: timeout,
	}
}

func (c *CircuitBreaker) PodeExecutar() bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	switch c.estado {
	case Fechado:
		return true
	case Aberto:
		if time.Since(c.ultimaFalha) > c.timeout {
			c.estado = MeioAberto
			return true
		}
		return false
	case MeioAberto:
		return true
	}
	return false
}

func (c *CircuitBreaker) RegistrarSucesso() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.falhas = 0
	c.estado = Fechado
}

func (c *CircuitBreaker) RegistrarFalha() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.falhas++
	c.ultimaFalha = time.Now()
	if c.falhas >= c.limite {
		c.estado = Aberto
	}
}
