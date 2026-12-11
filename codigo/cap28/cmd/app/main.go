package main

import (
	"fmt"
	"os"
	"runtime"

	"exemplo/buildinfo/internal/feat"
)

// preenchidas pelo linker via -ldflags
var versao string
var dataBuild string

func main() {
	fmt.Printf("versao: %s\n", versao)
	fmt.Printf("data do build: %s\n", dataBuild)
	fmt.Printf("SO: %s\n", runtime.GOOS)
	fmt.Printf("arquitetura: %s\n", runtime.GOARCH)
	fmt.Printf("versão do Go: %s\n", runtime.Version())
	fmt.Printf("CPUs: %d\n", runtime.NumCPU())
	if len(os.Args) > 1 && os.Args[1] == "feat" {
		if feat.Ativo() {
			fmt.Println("funcionalidade especial: ativa")
		} else {
			fmt.Println("funcionalidade especial: inativa")
		}
	}
}
