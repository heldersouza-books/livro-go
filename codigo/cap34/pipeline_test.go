package main

import (
	"context"
	"sync"
	"testing"
)

func TestPipelineSoma(t *testing.T) {
	registros := []Registro{
		{ID: 1, Valor: 10},
		{ID: 2, Valor: 20},
		{ID: 3, Valor: 30},
	}

	ctx := context.Background()
	entrada := make(chan Registro, len(registros))

	go lerRegistros(ctx, registros, entrada)

	saida := make(chan Resultado, len(registros))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = processar(ctx, entrada, saida)
	}()

	resultados := agregar(ctx, saida)
	wg.Wait()

	total := 0.0
	for r := range resultados {
		total += r.Valor
	}

	if total != 120 {
		t.Fatalf("esperado 120, obteve %.2f", total)
	}
}
