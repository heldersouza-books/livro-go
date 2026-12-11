package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"example.com/precos/precospb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	creds := insecure.NewCredentials()
	conn, err := grpc.NewClient("127.0.0.1:50051",
		grpc.WithTransportCredentials(creds))
	if err != nil {
		log.Fatalf("falha ao conectar: %v", err)
	}
	defer conn.Close()

	c := precospb.NewPrecosClient(conn)
	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.Consultar(ctx,
		&precospb.ConsultaPreco{Produto: "teclado"})
	if err != nil {
		log.Fatalf("falha ao consultar: %v", err)
	}
	fmt.Printf("produto: teclado -> preco: %.2f %s\n",
		resp.Valor, resp.Moeda)
}
