package main

import "testing"

func TestRaceContador(t *testing.T) {
	var contador int
	for i := 0; i < 100; i++ {
		go func() { contador++ }()
	}
	// O race detector flagga este teste
	// quando rodado com -race
	_ = contador
}
