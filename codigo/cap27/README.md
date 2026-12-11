# Projeto do Capítulo 27: Servico de pedidos completo

Servico de pedidos integrando API REST, logs, testes e Docker (projeto final do Volume 1).

## Como executar

```bash
cd codigo/cap27
go run ./cmd/server
curl -s http://localhost:8080/pedidos?limit=2
```

## Como testar

```bash
go test ./...
go test -v ./cmd/server/...
```

## Docker

```bash
docker build -t servico-pedidos:latest .
docker run --rm -p 8080:8080 servico-pedidos:latest
```
