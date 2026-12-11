package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Pedido representa um pedido com tags
// para serialização JSON.
type Pedido struct {
	ID      int      `json:"id"`
	Cliente string   `json:"cliente"`
	Itens   []string `json:"itens"`
	Valor   float64  `json:"valor"`
}

// Importar lê pedidos de um CSV e grava
// um JSON. O CSV deve ter cabeçalho:
// id,cliente,itens,valor (itens separados
// por ponto-e-virgula).
func Importar(entrada, saida string) error {
	arquivo, err := os.Open(entrada)
	if err != nil {
		return fmt.Errorf("abrir entrada: %w", err)
	}
	defer arquivo.Close()

	leitor := csv.NewReader(arquivo)
	linhas, err := leitor.ReadAll()
	if err != nil {
		return fmt.Errorf("ler csv: %w", err)
	}
	if len(linhas) < 2 {
		return fmt.Errorf(
			"csv sem dados (apenas cabecalho ou vazio)")
	}

	var pedidos []Pedido
	for i, linha := range linhas[1:] {
		if len(linha) < 4 {
			return fmt.Errorf("linha %d com poucas colunas", i+2)
		}
		id, err := strconv.Atoi(linha[0])
		if err != nil {
			return fmt.Errorf("linha %d: id invalido: %w",
				i+2, err)
		}
		valor, err := strconv.ParseFloat(linha[3], 64)
		if err != nil {
			return fmt.Errorf("linha %d: valor invalido: %w",
				i+2, err)
		}
		itens := []string{}
		if linha[2] != "" {
			itens = strings.Split(linha[2], ";")
		}
		pedidos = append(pedidos, Pedido{
			ID:      id,
			Cliente: linha[1],
			Itens:   itens,
			Valor:   valor,
		})
	}

	jsonBytes, err := json.MarshalIndent(pedidos, "", "  ")
	if err != nil {
		return fmt.Errorf("gerar json: %w", err)
	}

	err = os.WriteFile(saida, jsonBytes, 0644)
	if err != nil {
		return fmt.Errorf("gravar saida: %w", err)
	}
	return nil
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("uso: importador ENTRADA.csv",
			"SAIDA.json")
		os.Exit(1)
	}
	if err := Importar(os.Args[1], os.Args[2]); err != nil {
		fmt.Println("erro:", err)
		os.Exit(1)
	}
	fmt.Println("importacao concluida")
}
