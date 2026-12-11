package main

import (
	"sync"
	"testing"
)

func TestContadorAtomico(t *testing.T) {
	contador.Store(0)
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incrementarContador()
		}()
	}
	wg.Wait()
	if lerContador() != 1000 {
		t.Fatalf("esperado 1000, obteve %d", lerContador())
	}
}

func BenchmarkContadorAtomico(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			incrementarContador()
		}
	})
}

func BenchmarkContadorMutex(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			incrementarContadorMutex()
		}
	})
}
