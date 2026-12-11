package main

import (
	"fmt"
	"sync"
)

var (
	contador int
	mu       sync.Mutex
)

func incrementar() {
	mu.Lock()
	contador++
	mu.Unlock()
}

func main() {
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
	fmt.Printf("contador: %d (esperado %d)\n", contador, n)
}
