package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

var (
	contador      atomic.Int64
	grupoBusca    singleflight.Group
	poolDeBuffers = sync.Pool{
		New: func() any {
			return make([]byte, 1024)
		},
	}
)

func incrementarContador() int64 {
	return contador.Add(1)
}

func lerContador() int64 {
	return contador.Load()
}

// Contador com mutex, para comparar com o atomico
// no benchmark (ver syncavancado_test.go).
var (
	contadorMutex sync.Mutex
	valorMutex    int64
)

func incrementarContadorMutex() int64 {
	contadorMutex.Lock()
	defer contadorMutex.Unlock()
	valorMutex++
	return valorMutex
}

func usarPool() []byte {
	return poolDeBuffers.Get().([]byte)
}

func buscarValor(chave string) (string, error) {
	// simula busca cara (banco, rede) com pequeno atraso
	time.Sleep(10 * time.Millisecond)
	return "valor-de-" + chave, nil
}

func buscarComSingleflight(chave string) (string, error) {
	resultado, err, compartilhado := grupoBusca.Do(
		chave, func() (any, error) {
			return buscarValor(chave)
		},
	)
	if err != nil {
		return "", err
	}
	if compartilhado {
		fmt.Printf("[singleflight] resultado "+
			"compartilhado para %s\n", chave)
	}
	return resultado.(string), nil
}
