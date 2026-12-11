package main

import "testing"

func BenchmarkSemOtimizacao(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ProcessarSemOtimizacao(1000)
	}
}

func BenchmarkOtimizado(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ProcessarOtimizado(1000)
	}
}
