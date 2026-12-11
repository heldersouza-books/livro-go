# Projeto do Capítulo 43: Mensageria e eventos

Processador de eventos de pedidos com NATS, consumo idempotente e publicação de eventos.

## Como executar

Requer NATS via Docker:

```bash
cd codigo/cap43
docker run --rm -d -p 4222:4222 nats
go run .
```

## Como testar

```bash
go test -race ./...
```

```bash
# publicar evento (outro terminal)
curl -X POST "http://localhost:8080/pedido?chave=pedido-1"

# mesmo evento com mesma chave (não deve duplicar)
curl -X POST "http://localhost:8080/pedido?chave=pedido-1"
```
