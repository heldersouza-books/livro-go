package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	http.HandleFunc("/health", health)
	slog.Info("servidor iniciado", "porta", porta)
	if err := http.ListenAndServe(":"+porta, nil); err != nil {
		slog.Error("erro ao iniciar servidor", "erro", err)
		os.Exit(1)
	}
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"status":"ok"}`)
}
