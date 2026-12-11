package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type ClienteResiliente struct {
	cliente     *http.Client
	circuit     *CircuitBreaker
	bulkhead    *Bulkhead
	maxRetries  int
	backoffBase time.Duration
}

func NovoClienteResiliente(
	circuit *CircuitBreaker,
	bulkhead *Bulkhead) *ClienteResiliente {
	return &ClienteResiliente{
		cliente:     &http.Client{Timeout: 5 * time.Second},
		circuit:     circuit,
		bulkhead:    bulkhead,
		maxRetries:  3,
		backoffBase: 100 * time.Millisecond,
	}
}

func (c *ClienteResiliente) Get(
	url string) ([]byte, error) {
	var ultimoErro error
	max := c.maxRetries
	for tentativa := 0; tentativa < max; tentativa++ {
		if !c.circuit.PodeExecutar() {
			return nil, fmt.Errorf("circuito aberto")
		}

		if err := c.bulkhead.Acquirir(); err != nil {
			return nil, fmt.Errorf("bulkhead cheio")
		}

		resp, err := c.cliente.Get(url)
		if err != nil {
			// O slot do bulkhead é liberado ao
			// fim de cada tentativa: um defer
			// aqui só liberaria no retorno de
			// Get e a próxima tentativa veria
			// o bulkhead cheio.
			c.bulkhead.Liberar()
			ultimoErro = err
			c.circuit.RegistrarFalha()
			time.Sleep(c.backoffBase *
				time.Duration(1<<tentativa))
			continue
		}

		if resp.StatusCode >= 500 {
			resp.Body.Close()
			c.bulkhead.Liberar()
			ultimoErro = fmt.Errorf(
				"erro do servidor: %d",
				resp.StatusCode)
			c.circuit.RegistrarFalha()
			time.Sleep(c.backoffBase *
				time.Duration(1<<tentativa))
			continue
		}

		dados, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		c.bulkhead.Liberar()
		if err != nil {
			return nil, err
		}

		c.circuit.RegistrarSucesso()
		return dados, nil
	}
	return nil, ultimoErro
}
