# Projeto do Capítulo 19: API de pedidos com middlewares, validacao e paginacao

API REST completa com GET/POST/PUT/DELETE, middlewares (logging, recovery), validacao e paginacao.

## Como executar

```bash
cd codigo/cap19
go run .
```

Em outro terminal (usa curl):

```bash
curl -s http://localhost:8080/pedidos?limit=2
curl -s http://localhost:8080/pedidos/1
curl -s -X POST http://localhost:8080/pedidos -d '{"cliente":"Dan","valor":50,"status":"novo"}'
```

## Como testar

```bash
go test -race ./...
```
