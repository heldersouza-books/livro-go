package main

import (
	"sync"
	"time"
)

type resultadoIdempotencia struct {
	corpo  string
	status int
	expira time.Time
}

type Idempotencia struct {
	mu          sync.Mutex
	cache       map[string]resultadoIdempotencia
	emAndamento map[string]*sync.Mutex
	ttl         time.Duration
}

func NovoIdempotencia(ttl time.Duration) *Idempotencia {
	i := &Idempotencia{
		cache:       make(map[string]resultadoIdempotencia),
		emAndamento: make(map[string]*sync.Mutex),
		ttl:         ttl,
	}
	go i.limpar()
	return i
}

func (i *Idempotencia) limpar() {
	for {
		time.Sleep(i.ttl)
		i.mu.Lock()
		for chave, r := range i.cache {
			if time.Now().After(r.expira) {
				delete(i.cache, chave)
			}
		}
		i.mu.Unlock()
	}
}

func (i *Idempotencia) Obter(
	chave string,
) (string, int, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	r, ok := i.cache[chave]
	if !ok || time.Now().After(r.expira) {
		return "", 0, false
	}
	return r.corpo, r.status, true
}

func (i *Idempotencia) Armazenar(
	chave, corpo string, status int,
) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.cache[chave] = resultadoIdempotencia{
		corpo:  corpo,
		status: status,
		expira: time.Now().Add(i.ttl),
	}
}

// Travar impede que duas requisições com a
// mesma chave executem o handler ao mesmo
// tempo: a segunda espera e depois encontra
// o resultado no cache. Um mutex por chave
// fica no mapa até o fim do processo.
func (i *Idempotencia) Travar(chave string) func() {
	i.mu.Lock()
	m, ok := i.emAndamento[chave]
	if !ok {
		m = &sync.Mutex{}
		i.emAndamento[chave] = m
	}
	i.mu.Unlock()
	m.Lock()
	return func() { m.Unlock() }
}
