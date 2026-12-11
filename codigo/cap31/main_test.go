package main

import (
	"sync"
	"testing"
)

func TestContadorConcorrente(t *testing.T) {
	const n = 1000
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incrementar()
		}()
	}

	wg.Wait()
	if contador != n {
		t.Fatalf("contador = %d, esperado %d", contador, n)
	}
}
