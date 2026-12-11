# Projeto do Capítulo 23: Serviço de preços via gRPC

Serviço gRPC com contrato definido em `precos.proto`, código gerado com `protoc`, servidor e cliente.

## Estrutura

```
codigo/cap23/
├── go.mod
├── precos.proto
├── precospb/              (código gerado pelo protoc)
│   ├── precos.pb.go
│   └── precos_grpc.pb.go
├── cmd/server/main.go     (servidor gRPC)
├── cmd/client/main.go     (cliente gRPC)
└── README.md
```

## Gerar o código Go a partir do .proto

Requer `protoc`, `protoc-gen-go` e `protoc-gen-go-grpc` instalados.

```bash
cd codigo/cap23
protoc --go_out=. --go_opt=paths=source_relative \
       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
       precos.proto
```

## Como executar

```bash
# Terminal 1: servidor
cd codigo/cap23
go run ./cmd/server

# Terminal 2: cliente
go run ./cmd/client
```

Resultado esperado:
```
produto: teclado -> preco: 199.90 BRL
```

## Como validar

```bash
gofmt -l .
go vet ./...
go build ./...
go test ./...
```
