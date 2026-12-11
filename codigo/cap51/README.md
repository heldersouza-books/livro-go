# Projeto do Capítulo 51: Testes avançados

Testes de unidade, integração e contrato para servidor de pedidos, com benchmark de carga. Os testes usam `httptest` com o servidor em memória; testcontainers com PostgreSQL é o Desafio do capítulo.

## Como executar

```bash
cd codigo/cap51

# testes (unidade, integração e contrato)
go test -race -v ./...

# teste de carga (benchmark)
go test -bench . -benchmem -run '^$' ./...

# servidor
go run .
```

O servidor escuta em `:8080`: `POST /pedido` cria, `GET /pedido/{id}` busca.
