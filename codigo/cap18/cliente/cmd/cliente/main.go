package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

// consultar faz GET na URL e devolve o status
// e o corpo como string.
func consultar(url string) (int, string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, "", fmt.Errorf("erro na requisicao: %w", err)
	}
	defer resp.Body.Close()

	corpo, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", fmt.Errorf("erro ao ler corpo: %w", err)
	}
	return resp.StatusCode, string(corpo), nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: cliente URL")
		os.Exit(1)
	}
	status, corpo, err := consultar(os.Args[1])
	if err != nil {
		fmt.Println("erro:", err)
		os.Exit(1)
	}
	fmt.Printf("status: %d\n", status)
	fmt.Println(corpo)
}
