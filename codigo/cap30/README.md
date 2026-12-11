# Projeto do Capítulo 30: Garbage collector e ajuste fino

Servico com carga de alocacao; ajuste GOGC e GOMEMLIMIT, analise com go tool trace.

## Como executar

```bash
cd codigo/cap30
go run ./cmd/app &
for i in $(seq 1 100); do curl -s http://localhost:8080/alocar > /dev/null; done
GOMEMLIMIT=256MiB go run ./cmd/app
```

## Como rastrear GC

```bash
go test -trace trace.out ./...
go tool trace trace.out
```
