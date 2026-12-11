package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("=== Go Healthcheck ===")
	fmt.Printf("Sistema Operacional: %s\n", runtime.GOOS)
	fmt.Printf("Arquitetura: %s\n", runtime.GOARCH)
	fmt.Printf("Versão do Go: %s\n", runtime.Version())
	fmt.Printf("CPUs disponíveis: %d\n", runtime.NumCPU())
}
