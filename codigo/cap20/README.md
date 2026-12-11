# Projeto do Capítulo 20: Repositorio de pedidos em PostgreSQL com transacoes

CRUD de pedidos com database/sql, driver lib/pq e transacao (pedido + baixa de estoque).

## Como executar

Requer PostgreSQL local e rede para baixar github.com/lib/pq.

```bash
cd codigo/cap20
export PEDIDOS_DSN="host=localhost port=5432 user=postgres password=postgres dbname=pedidos sslmode=disable"
go mod tidy
go run .
```
