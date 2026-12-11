package main

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

// Cache é o que o serviço precisa de um
// cache: ler, escrever com TTL e invalidar.
// CacheRedis implementa; os testes usam
// um falso em memória, sem precisar de
// um servidor Redis.
type Cache interface {
	Obter(ctx context.Context, chave string) ([]byte, bool)
	Armazenar(ctx context.Context, chave string,
		valor []byte, ttl time.Duration) error
	Invalidar(ctx context.Context, chave string) error
	ChaveProduto(id int) string
}

type ServicoProduto struct {
	repo   *Repositorio
	cache  Cache
	ttl    time.Duration
	ctx    context.Context
	hits   atomic.Int64
	misses atomic.Int64
}

func NovoServicoProduto(
	repo *Repositorio, cache Cache, ttl time.Duration,
) *ServicoProduto {
	return &ServicoProduto{
		repo:  repo,
		cache: cache,
		ttl:   ttl,
		ctx:   context.Background(),
	}
}

func (s *ServicoProduto) BuscarProduto(
	id int,
) (Produto, bool) {
	chave := s.cache.ChaveProduto(id)

	// tente cache primeiro
	ctx, cancel := context.WithTimeout(s.ctx, 2*time.Second)
	defer cancel()
	if dados, encontrado :=
		s.cache.Obter(ctx, chave); encontrado {
		p, err := deserializar(dados)
		if err == nil {
			s.hits.Add(1)
			slog.Info("cache hit", "chave", chave)
			return p, true
		}
	}
	s.misses.Add(1)

	// cache miss: consulte o banco
	p, encontrado := s.repo.Buscar(id)
	if !encontrado {
		return Produto{}, false
	}

	// armazene no cache com TTL
	dados, err := serializar(p)
	if err == nil {
		if err := s.cache.Armazenar(
			ctx, chave, dados, s.ttl); err != nil {
			slog.Error("erro ao armazenar no cache",
				"erro", err)
		}
	}

	slog.Info("cache miss", "chave", chave)
	return p, true
}

func (s *ServicoProduto) AtualizarProduto(
	id int, novoNome string, novoPreco float64,
) (Produto, bool) {
	p, encontrado := s.repo.Buscar(id)
	if !encontrado {
		return Produto{}, false
	}
	p.Nome = novoNome
	p.Preco = novoPreco
	s.repo.Salvar(p)

	// invalide o cache
	chave := s.cache.ChaveProduto(id)
	ctx, cancel := context.WithTimeout(s.ctx, 2*time.Second)
	defer cancel()
	if err := s.cache.Invalidar(ctx, chave); err != nil {
		slog.Error("erro ao invalidar cache", "erro", err)
	}

	return p, true
}

// Estatisticas devolve os contadores de
// cache hit e miss desde o início.
func (s *ServicoProduto) Estatisticas() (int64, int64) {
	return s.hits.Load(), s.misses.Load()
}
