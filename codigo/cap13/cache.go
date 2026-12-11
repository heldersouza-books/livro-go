package main

import (
	"sync"
	"time"
)

// cacheEntry guarda um valor e o instante
// em que expira.
type cacheEntry[V any] struct {
	valor    V
	expiraEm time.Time
}

// Cache é um mapa genérico protegido
// por mutex, com expiração por TTL.
type Cache[K comparable, V any] struct {
	mu    sync.RWMutex
	items map[K]cacheEntry[V]
}

// NovoCache cria um cache vazio.
func NovoCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{items: make(map[K]cacheEntry[V])}
}

// Get devolve o valor associado à chave
// e true se existir e não expirou.
func (c *Cache[K, V]) Get(chave K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entrada, ok := c.items[chave]
	if !ok || time.Now().After(entrada.expiraEm) {
		var zero V
		return zero, false
	}
	return entrada.valor, true
}

// Set armazena o valor com o TTL informado.
func (c *Cache[K, V]) Set(
	chave K, valor V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[chave] = cacheEntry[V]{
		valor:    valor,
		expiraEm: time.Now().Add(ttl),
	}
}

// Delete remove a chave do cache.
func (c *Cache[K, V]) Delete(chave K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, chave)
}

// LimparExpirados remove todas as entradas
// cujo TTL venceu.
func (c *Cache[K, V]) LimparExpirados() {
	c.mu.Lock()
	defer c.mu.Unlock()
	agora := time.Now()
	for chave, entrada := range c.items {
		if agora.After(entrada.expiraEm) {
			delete(c.items, chave)
		}
	}
}
