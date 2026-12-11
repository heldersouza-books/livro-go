package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"strings"
)

// Processar concatena com +: aloca a cada iteracao.
func Processar(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += "item"
	}
	return s
}

// ProcessarRapido usa strings.Builder: menos alocacoes.
func ProcessarRapido(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("item")
	}
	return b.String()
}

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	http.HandleFunc("/", func(w http.ResponseWriter,
		r *http.Request) {
		fmt.Fprintf(w, "servico de perfil rodando em :%s\n",
			porta)
	})
	log.Fatal(http.ListenAndServe(":"+porta, nil))
}
