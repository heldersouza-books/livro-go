package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"
)

type PublicadorOutbox struct {
	repo *Repositorio
}

func NovoPublicadorOutbox(
	repo *Repositorio) *PublicadorOutbox {
	return &PublicadorOutbox{repo: repo}
}

func (p *PublicadorOutbox) PublicarPendentes(
	limite int) error {
	eventos, err := p.repo.
		ListarOutboxNaoPublicados(limite)
	if err != nil {
		return err
	}

	for _, evento := range eventos {
		if err := p.publicarUm(evento); err != nil {
			slog.Error("erro ao publicar evento",
				"id", evento.ID, "erro", err)
			continue
		}
		if err := p.repo.
			MarcarPublicado(evento.ID); err != nil {
			slog.Error(
				"erro ao marcar como publicado",
				"id", evento.ID, "erro", err)
		}
	}
	return nil
}

func (p *PublicadorOutbox) publicarUm(
	evento EventoOutbox) error {
	var payload map[string]interface{}
	if err := json.Unmarshal(
		evento.Payload, &payload); err != nil {
		return fmt.Errorf(
			"erro ao decodificar payload: %w", err)
	}
	slog.Info("publicando evento",
		"id", evento.ID,
		"tipo", evento.Tipo,
		"payload", payload)
	return nil
}

func (p *PublicadorOutbox) Loop(
	ctx context.Context,
	intervalo time.Duration) {
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := p.PublicarPendentes(10); err != nil {
				slog.Error(
					"erro no ciclo de publicacao",
					"erro", err)
			}
		}
	}
}
