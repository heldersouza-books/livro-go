# Projeto do Capítulo 39: Padrões de projeto idiomáticos em Go

Cliente HTTP com functional options, middleware de log/auth e injeção de dependência manual.

## Como executar

```bash
cd codigo/cap39
go run ./cmd/app
curl -H "Authorization: Bearer secreto" http://localhost:8080/dados/1
curl http://localhost:8080/dados/1  # deve retornar 401
```

## Como testar

```bash
go test ./...
```

O token de autenticação vem de `AUTH_TOKEN` (padrão `secreto`
para a demonstração).
