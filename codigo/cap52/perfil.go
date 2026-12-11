package main

import "strings"

// ProcessarSemOtimizacao concatena com +
// (muitas alocações).
func ProcessarSemOtimizacao(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += "item"
	}
	return s
}

// ProcessarOtimizado concatena com
// strings.Builder (poucas alocações).
func ProcessarOtimizado(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("item")
	}
	return b.String()
}
