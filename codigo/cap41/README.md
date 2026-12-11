# Projeto do Capítulo 41: Design de APIs avançado

API de pedidos com idempotência, paginação por cursor e contrato OpenAPI.

## Como executar

```bash
cd codigo/cap41
go run .
```

## Como testar

```bash
go test -race ./...
```

```bash
# criar pedido com idempotência
curl -X POST http://localhost:8080/pedidos \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: chave-unica-1" \
  -d '{"cliente":"Dan","valor":50,"status":"novo"}'

# mesma chave - retorna resultado cacheado
curl -X POST http://localhost:8080/pedidos \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: chave-unica-1" \
  -d '{"cliente":"Dan","valor":50,"status":"novo"}'

# listar com paginação
curl "http://localhost:8080/pedidos?limit=2"
curl "http://localhost:8080/pedidos?cursor=2&limit=2"
```
