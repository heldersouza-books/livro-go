package main

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sync/errgroup"
)

type Registro struct {
	ID    int
	Valor float64
}

type Resultado struct {
	ID    int
	Valor float64
	Erro  error
}

func lerRegistros(
	ctx context.Context,
	registros []Registro,
	saida chan<- Registro,
) error {
	defer close(saida)
	for _, r := range registros {
		select {
		case saida <- r:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func processar(
	ctx context.Context,
	entrada <-chan Registro,
	saida chan<- Resultado,
) error {
	defer close(saida)
	for r := range entrada {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if r.Valor < 0 {
			select {
			case saida <- Resultado{
				ID: r.ID, Erro: errors.New("valor invalido"),
			}:
			case <-ctx.Done():
				return ctx.Err()
			}
			continue
		}
		select {
		case saida <- Resultado{ID: r.ID, Valor: r.Valor * 2}:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func agregar(
	ctx context.Context,
	saidas ...<-chan Resultado,
) <-chan Resultado {
	out := make(chan Resultado)
	var wg sync.WaitGroup
	for _, s := range saidas {
		wg.Add(1)
		go func(s <-chan Resultado) {
			defer wg.Done()
			for r := range s {
				select {
				case out <- r:
				case <-ctx.Done():
					return
				}
			}
		}(s)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	registros := []Registro{
		{ID: 1, Valor: 10},
		{ID: 2, Valor: 20},
		{ID: 3, Valor: -5},
		{ID: 4, Valor: 40},
	}

	g, ctx := errgroup.WithContext(context.Background())

	entrada := make(chan Registro, len(registros))
	saidas := make([]<-chan Resultado, 3)

	g.Go(func() error {
		return lerRegistros(ctx, registros, entrada)
	})

	for i := 0; i < 3; i++ {
		s := make(chan Resultado, len(registros))
		saidas[i] = s
		g.Go(func() error {
			return processar(ctx, entrada, s)
		})
	}

	saidaFinal := agregar(ctx, saidas...)

	total := 0.0
	erros := 0
	for r := range saidaFinal {
		if r.Erro != nil {
			fmt.Printf("registro %d: erro %v\n", r.ID, r.Erro)
			erros++
			continue
		}
		total += r.Valor
	}

	if err := g.Wait(); err != nil {
		fmt.Println("erro no pipeline:", err)
	}

	fmt.Printf("total: %.2f (erros: %d)\n", total, erros)
}
