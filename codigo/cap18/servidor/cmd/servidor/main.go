package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Produto é um item do catálogo.
type Produto struct {
	ID    int     `json:"id"`
	Nome  string  `json:"nome"`
	Preco float64 `json:"preco"`
}

// produtos só é lido após a inicialização,
// por isso é seguro sem mutex.
var produtos = []Produto{
	{ID: 1, Nome: "Teclado", Preco: 199.90},
	{ID: 2, Nome: "Mouse", Preco: 89.90},
	{ID: 3, Nome: "Monitor", Preco: 899.00},
}

// listaProdutos responde a lista completa em JSON.
func listaProdutos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "metodo nao permitido",
			http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(produtos)
}

// buscaProduto responde um produto pelo id
// extraído do caminho (/produto/1).
func buscaProduto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "metodo nao permitido",
			http.StatusMethodNotAllowed)
		return
	}
	caminho := strings.TrimPrefix(r.URL.Path, "/produto/")
	id, err := strconv.Atoi(caminho)
	if err != nil {
		http.Error(w, "id invalido", http.StatusBadRequest)
		return
	}
	for _, p := range produtos {
		if p.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(p)
			return
		}
	}
	http.Error(w, "produto nao encontrado",
		http.StatusNotFound)
}

// novoMux registra as rotas do catálogo.
func novoMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/produtos", listaProdutos)
	mux.HandleFunc("/produto/", buscaProduto)
	return mux
}

func main() {
	mux := novoMux()

	fmt.Println("servidor escutando em :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Printf("erro ao iniciar servidor: %v\n", err)
	}
}
