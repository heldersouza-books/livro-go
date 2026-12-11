# Projeto do Capítulo 44: Banco de dados avançado e padrão outbox

Outbox transacional com PostgreSQL — grava pedido e evento na mesma transação, publicador lê e publica eventos pendentes.

## Como executar

Requer PostgreSQL (via Docker):

```bash
cd codigo/cap44
export PEDIDOS_DSN="host=localhost port=5432 user=postgres password=postgres dbname=pedidos sslmode=disable"
go mod tidy
go run .
```

## Como testar

```bash
go test ./...  # sem PEDIDOS_DSN, os testes de
               # integração são ignorados
```

```bash
curl -X POST http://localhost:8080/pedido \
  -H "Content-Type: application/json" \
  -d '{"cliente":"Ana","valor":199.90,"status":"novo"}'

psql -h localhost -U postgres -d pedidos -c "SELECT * FROM outbox;"
```
