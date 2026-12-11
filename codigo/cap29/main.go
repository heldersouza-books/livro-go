package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	http.HandleFunc("/", func(w http.ResponseWriter,
		r *http.Request) {
		fmt.Fprintf(w, "processado: %s\n",
			ProcessarPedidoRapido(100))
	})
	fmt.Printf("servidor em :%s\n", porta)
	log.Fatal(http.ListenAndServe(":"+porta, nil))
}
