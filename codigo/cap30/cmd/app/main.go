package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func alocar() []byte {
	return make([]byte, 256*1024)
}

func handler(w http.ResponseWriter, r *http.Request) {
	dados := alocar()
	_ = dados
	fmt.Fprintf(w, "alocado OK\n")
}

func main() {
	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	http.HandleFunc("/alocar", handler)
	fmt.Printf("servidor em :%s\n", porta)
	log.Fatal(http.ListenAndServe(":"+porta, nil))
}
