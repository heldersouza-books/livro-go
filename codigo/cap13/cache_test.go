package main

import (
	"sync"
	"testing"
	"time"
)

func TestCacheSetGet(t *testing.T) {
	c := NovoCache[string, int]()
	c.Set("teclado", 199, time.Minute)
	v, ok := c.Get("teclado")
	if !ok || v != 199 {
		t.Errorf("Get(\"teclado\") = %d, %v; quero 199, true", v, ok)
	}
	if _, ok := c.Get("mouse"); ok {
		t.Error("Get(\"mouse\") = true; quero false")
	}
}

func TestCacheExpiracao(t *testing.T) {
	c := NovoCache[string, int]()
	c.Set("teclado", 199, 10*time.Millisecond)
	time.Sleep(20 * time.Millisecond)
	if _, ok := c.Get("teclado"); ok {
		t.Error("Get após o TTL = true; quero false")
	}
}

func TestCacheDeleteELimparExpirados(t *testing.T) {
	c := NovoCache[string, int]()
	c.Set("a", 1, time.Minute)
	c.Set("b", 2, 10*time.Millisecond)
	c.Delete("a")
	if _, ok := c.Get("a"); ok {
		t.Error("Get(\"a\") após Delete = true; quero false")
	}
	time.Sleep(20 * time.Millisecond)
	c.LimparExpirados()
	if _, ok := c.Get("b"); ok {
		t.Error("Get(\"b\") após LimparExpirados = true; quero false")
	}
}

func TestCacheConcorrente(t *testing.T) {
	c := NovoCache[int, int]()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			c.Set(n, n, time.Minute)
			c.Get(n)
		}(i)
	}
	wg.Wait()
}
