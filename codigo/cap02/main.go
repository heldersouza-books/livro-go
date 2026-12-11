package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	fmt.Println("=== Build Info Report ===")

	info, ok := debug.ReadBuildInfo()
	if !ok {
		fmt.Println("Erro: Informações de build não disponíveis.")
		return
	}

	fmt.Printf("Caminho do Módulo: %s\n", info.Main.Path)
	fmt.Printf("Versão do Go: %s\n", info.GoVersion)

	if len(info.Settings) > 0 {
		fmt.Println("Configurações de Compilação:")
		for _, setting := range info.Settings {
			fmt.Printf("  - %s: %s\n", setting.Key, setting.Value)
		}
	}
}
