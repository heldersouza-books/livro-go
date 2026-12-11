# Projeto do Capítulo 42: Cache com Redis

Cache-aside com Redis, TTL e invalidação. Funciona sem Redis (apenas banco).

## Como executar

```bash
cd codigo/cap42

# com Redis (opcional)
docker run --rm -d -p 6379:6379 redis:alpine
go run .

# sem Redis
go run .
```

## Como testar

```bash
go test -race ./...
```

```bash
curl http://localhost:8080/produto/1
curl http://localhost:8080/metricas
```
