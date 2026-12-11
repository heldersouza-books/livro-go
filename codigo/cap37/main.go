package main

import "fmt"

func main() {
	fmt.Println("=== Diagnostico de Concorrencia ===")
	fmt.Println()
	fmt.Println("1. Goroutine leak:")
	leakGoroutine()
	fmt.Println()
	fmt.Println("2. Deadlock (descomentar para testar):")
	// Para testar, descomente as duas linhas abaixo.
	// Sem o select{}, o main termina e o processo
	// sai antes do detector de deadlock agir.
	// causarDeadlock()
	// select {}
	fmt.Println()
	fmt.Println("3. Race condition " +
		"(rodar com -race para detectar):")
	causarRace()
	fmt.Println()
	fmt.Println("Diagnostico:")
	fmt.Println("  - go test -race ./...  (detecta race)")
	fmt.Println("  - go tool pprof -goroutine " +
		"(mostra goroutines bloqueadas)")
	fmt.Println("  - go tool trace " +
		"(mostra ciclo de vida das goroutines)")
}
