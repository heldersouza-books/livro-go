# Projeto do Capítulo 21: Servico com slog, metricas e health checks

Servico observavel com log/slog, expvar (metricas), /health e desligamento gracioso.

## Como executar

```bash
cd codigo/cap21
go run .
LOG_LEVEL=debug go run .
```

Em outro terminal:

```bash
curl -s http://localhost:8080/health
curl -s http://localhost:8080/pedidos
curl -s http://localhost:8080/debug/vars
```

## Como testar

```bash
go test -race ./...
```
