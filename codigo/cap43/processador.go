package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
)

type Processador struct {
	repo     *RepositorioPedidos
	dedup    *RepositorioEventosProcessados
	publicar func(topico string, dados []byte) error
}

func (p *Processador) ProcessarEvento(dados []byte) error {
	var evento struct {
		ID      int     `json:"id"`
		Cliente string  `json:"cliente"`
		Valor   float64 `json:"valor"`
		Chave   string  `json:"chave"`
	}
	if err := json.Unmarshal(dados, &evento); err != nil {
		return fmt.Errorf("erro ao decodificar evento: %w", err)
	}
	if evento.Chave == "" {
		return fmt.Errorf(
			"evento sem chave de deduplicação")
	}

	if !p.dedup.MarcarSeNovo(evento.Chave) {
		slog.Info("evento duplicado ignorado",
			"chave", evento.Chave)
		return nil
	}

	pedido := Pedido{
		ID:      evento.ID,
		Cliente: evento.Cliente,
		Valor:   evento.Valor,
		Status:  "processado",
	}
	p.repo.Salvar(pedido)

	// publica evento de confirmação
	confirmacao, err := json.Marshal(map[string]interface{}{
		"pedidoID": pedido.ID,
		"status":   pedido.Status,
	})
	if err != nil {
		return fmt.Errorf(
			"erro ao codificar confirmação: %w", err)
	}
	if err := p.publicar(
		"pedidos.confirmado", confirmacao); err != nil {
		slog.Error("erro ao publicar confirmação",
			"erro", err)
	}

	slog.Info("pedido processado",
		"id", pedido.ID, "cliente", pedido.Cliente)
	return nil
}
