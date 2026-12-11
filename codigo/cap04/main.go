package main

import (
	"fmt"
)

type Solicitacao struct {
	Nome              string
	Score             int
	RendaMensal       float64
	DividaMensal      float64
	MesesEmprego      int
	HistoricoNegativo bool
	ValorSolicitado   float64
}

type Resultado struct {
	Aprovado bool
	Limite   float64
	Motivos  []string
}

const (
	ScoreMinimoAutoAprovacao = 750
	ScoreMinimoAnalise       = 600
	MaxDividaRendaRatio      = 0.35
	MinMesesEmprego          = 6
	MultiplicadorLimite      = 3.0
	LimiteMaximo             = 100_000.00
)

const MotivoManual = "Encaminhado para análise manual"

func avaliarCredito(s Solicitacao) Resultado {
	r := Resultado{Motivos: make([]string, 0)}

	if s.Score < ScoreMinimoAnalise {
		msg := fmt.Sprintf(
			"Score %d abaixo do mínimo (%d)",
			s.Score, ScoreMinimoAnalise)
		r.Motivos = append(r.Motivos, msg)
		return r
	}

	if s.RendaMensal > 0 &&
		s.DividaMensal/s.RendaMensal >
			MaxDividaRendaRatio {
		ratio := s.DividaMensal / s.RendaMensal * 100
		msg := fmt.Sprintf(
			"Dívida/renda %.1f%% excede %.0f%%",
			ratio, MaxDividaRendaRatio*100)
		r.Motivos = append(r.Motivos, msg)
		return r
	}

	if s.MesesEmprego < MinMesesEmprego {
		msg := fmt.Sprintf(
			"Emprego de %d meses inferior a %d",
			s.MesesEmprego, MinMesesEmprego)
		r.Motivos = append(r.Motivos, msg)
		return r
	}

	if s.HistoricoNegativo {
		r.Motivos = append(r.Motivos,
			"Restrição em órgãos de proteção ao crédito")
		return r
	}

	limite := s.RendaMensal * MultiplicadorLimite
	if limite > LimiteMaximo {
		limite = LimiteMaximo
	}
	r.Limite = limite

	if s.ValorSolicitado > limite {
		msg := fmt.Sprintf(
			"Valor R$ %.2f excede limite R$ %.2f",
			s.ValorSolicitado, limite)
		r.Motivos = append(r.Motivos, msg)
		return r
	}

	switch {
	case s.Score >= ScoreMinimoAutoAprovacao:
		r.Aprovado = true
		r.Motivos = append(r.Motivos,
			"Aprovado automaticamente (score excelente)")
	case s.Score >= ScoreMinimoAnalise:
		r.Aprovado = false
		r.Motivos = append(r.Motivos, MotivoManual)
	}

	return r
}

func main() {
	solicitacoes := []Solicitacao{
		{
			Nome:              "Ana Silva",
			Score:             780,
			RendaMensal:       12000,
			DividaMensal:      2000,
			MesesEmprego:      24,
			HistoricoNegativo: false,
			ValorSolicitado:   30000,
		},
		{
			Nome:              "Bruno Costa",
			Score:             720,
			RendaMensal:       8000,
			DividaMensal:      1500,
			MesesEmprego:      12,
			HistoricoNegativo: false,
			ValorSolicitado:   20000,
		},
		{
			Nome:              "Carla Dias",
			Score:             580,
			RendaMensal:       15000,
			DividaMensal:      1000,
			MesesEmprego:      36,
			HistoricoNegativo: false,
			ValorSolicitado:   10000,
		},
		{
			Nome:              "Daniel Souza",
			Score:             800,
			RendaMensal:       5000,
			DividaMensal:      2000,
			MesesEmprego:      18,
			HistoricoNegativo: false,
			ValorSolicitado:   15000,
		},
		{
			Nome:              "Eduardo Lima",
			Score:             750,
			RendaMensal:       10000,
			DividaMensal:      1000,
			MesesEmprego:      3,
			HistoricoNegativo: false,
			ValorSolicitado:   25000,
		},
		{
			Nome:              "Fernanda Alves",
			Score:             810,
			RendaMensal:       9000,
			DividaMensal:      500,
			MesesEmprego:      24,
			HistoricoNegativo: true,
			ValorSolicitado:   20000,
		},
		{
			Nome:              "Gabriel Rocha",
			Score:             770,
			RendaMensal:       6000,
			DividaMensal:      800,
			MesesEmprego:      12,
			HistoricoNegativo: false,
			ValorSolicitado:   25000,
		},
	}

	fmt.Println("=== Motor de Regras de " +
		"Aprovação de Crédito ===")
	fmt.Println()

	for i, sol := range solicitacoes {
		resultado := avaliarCredito(sol)

		status := "NEGADO"
		if resultado.Aprovado {
			status = "APROVADO"
		} else if len(resultado.Motivos) == 1 &&
			resultado.Motivos[0] == MotivoManual {
			status = "ANÁLISE MANUAL"
		}

		fmt.Printf("--- Solicitação %d: %s ---\n",
			i+1, sol.Nome)
		fmt.Printf("Score: %d | Renda: R$ %.2f | "+
			"Dívida: R$ %.2f | Emprego: %d meses | "+
			"Histórico: %v | Solicitado: R$ %.2f\n",
			sol.Score, sol.RendaMensal,
			sol.DividaMensal, sol.MesesEmprego,
			sol.HistoricoNegativo, sol.ValorSolicitado)
		fmt.Printf("Decisão: %s | Limite calculado: R$ %.2f\n",
			status, resultado.Limite)
		fmt.Println("Motivos:")
		for _, m := range resultado.Motivos {
			fmt.Printf("  - %s\n", m)
		}
		fmt.Println()
	}
}
