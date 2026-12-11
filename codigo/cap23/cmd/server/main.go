package main

import (
	"context"
	"fmt"
	"log"
	"net"

	"example.com/precos/precospb"
	"google.golang.org/grpc"
)

type servidor struct {
	precospb.UnimplementedPrecosServer
}

func (s *servidor) Consultar(
	ctx context.Context,
	req *precospb.ConsultaPreco,
) (*precospb.RespostaPreco, error) {
	valor := float32(199.90)
	if req.Produto == "mouse" {
		valor = 89.90
	}
	return &precospb.RespostaPreco{
		Valor: valor,
		Moeda: "BRL",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("falha ao ouvir: %v", err)
	}
	s := grpc.NewServer()
	precospb.RegisterPrecosServer(s, &servidor{})
	fmt.Println("gRPC servidor escutando em :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("falha ao servir: %v", err)
	}
}
