package main

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
)

type Publicador struct {
	nc *nats.Conn
}

// NovoPublicador usa uma conexão NATS já
// aberta (a mesma do consumidor): uma só
// conexão por processo.
func NovoPublicador(nc *nats.Conn) *Publicador {
	return &Publicador{nc: nc}
}

func (p *Publicador) PublicarPedidoCriado(
	id int, cliente string, valor float64, chave string,
) error {
	evento, err := json.Marshal(map[string]interface{}{
		"id":      id,
		"cliente": cliente,
		"valor":   valor,
		"chave":   chave,
	})
	if err != nil {
		return fmt.Errorf(
			"erro ao codificar evento: %w", err)
	}
	err = p.nc.Publish("pedidos.criado", evento)
	if err != nil {
		return fmt.Errorf("erro ao publicar: %w", err)
	}
	slog.Info("evento publicado",
		"topico", "pedidos.criado", "id", id)
	return nil
}
