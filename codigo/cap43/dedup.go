package main

import (
	"sync"
	"time"
)

type RepositorioEventosProcessados struct {
	mu     sync.Mutex
	chaves map[string]time.Time
	ttl    time.Duration
}

func NovoRepositorioEventosProcessados(
	ttl time.Duration,
) *RepositorioEventosProcessados {
	r := &RepositorioEventosProcessados{
		chaves: make(map[string]time.Time),
		ttl:    ttl,
	}
	go r.limpar()
	return r
}

func (r *RepositorioEventosProcessados) limpar() {
	for {
		time.Sleep(r.ttl)
		r.mu.Lock()
		agora := time.Now()
		for chave, expira := range r.chaves {
			if agora.After(expira) {
				delete(r.chaves, chave)
			}
		}
		r.mu.Unlock()
	}
}

func (r *RepositorioEventosProcessados) JaProcessado(
	chave string,
) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	expira, ok := r.chaves[chave]
	if !ok || time.Now().After(expira) {
		return false
	}
	return true
}

// MarcarSeNovo marca a chave como processada
// e devolve true — ou devolve false se ela
// já estava marcada. Checagem e marcação
// acontecem sob o mesmo lock, então duas
// entregas concorrentes do mesmo evento
// não processam duas vezes.
func (r *RepositorioEventosProcessados) MarcarSeNovo(
	chave string,
) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if expira, ok := r.chaves[chave]; ok &&
		time.Now().Before(expira) {
		return false
	}
	r.chaves[chave] = time.Now().Add(r.ttl)
	return true
}
