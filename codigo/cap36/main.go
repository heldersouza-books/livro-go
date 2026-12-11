package main

import (
	"fmt"
	"sync"
)

func main() {
	// contador atomico
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			incrementarContador()
		}()
	}
	wg.Wait()
	fmt.Printf("contador final: %d\n", lerContador())

	// pool de objetos: Get, usa, devolve com Put.
	// (Devolver antes de usar seria erro: o objeto
	// pode ser reutilizado por outra goroutine.)
	buf := usarPool()
	fmt.Printf("tamanho do buffer do pool: %d\n", len(buf))
	poolDeBuffers.Put(buf)

	// singleflight: mesma chave, duas vezes
	var wgSF sync.WaitGroup
	wgSF.Add(2)
	var r1, r2 string
	var e1, e2 error
	go func() {
		defer wgSF.Done()
		r1, e1 = buscarComSingleflight("chave-A")
	}()
	go func() {
		defer wgSF.Done()
		r2, e2 = buscarComSingleflight("chave-A")
	}()
	wgSF.Wait()
	if e1 != nil || e2 != nil {
		fmt.Println("erro na busca:", e1, e2)
		return
	}
	fmt.Printf("resultado 1: %s, resultado 2: %s\n", r1, r2)
}
