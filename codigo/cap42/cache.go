package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheRedis struct {
	cliente *redis.Client
}

func NovoCacheRedis(endereco string) *CacheRedis {
	return &CacheRedis{
		cliente: redis.NewClient(&redis.Options{
			Addr: endereco,
		}),
	}
}

func (c *CacheRedis) Obter(
	ctx context.Context, chave string,
) ([]byte, bool) {
	resultado, err := c.cliente.Get(ctx, chave).Result()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		slog.Warn("erro ao consultar cache",
			"erro", err)
		return nil, false
	}
	return []byte(resultado), true
}

func (c *CacheRedis) Armazenar(
	ctx context.Context, chave string,
	valor []byte, ttl time.Duration,
) error {
	return c.cliente.Set(ctx, chave, valor, ttl).Err()
}

func (c *CacheRedis) Invalidar(
	ctx context.Context, chave string,
) error {
	return c.cliente.Del(ctx, chave).Err()
}

func (c *CacheRedis) ChaveProduto(id int) string {
	return fmt.Sprintf("produto:%d", id)
}

func (c *CacheRedis) Disponivel() bool {
	ctx, cancel := context.WithTimeout(
		context.Background(), 2*time.Second)
	defer cancel()
	return c.cliente.Ping(ctx).Err() == nil
}

func serializar(p Produto) ([]byte, error) {
	return json.Marshal(p)
}

func deserializar(dados []byte) (Produto, error) {
	var p Produto
	if err := json.Unmarshal(dados, &p); err != nil {
		return Produto{}, err
	}
	return p, nil
}
