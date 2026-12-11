# Projeto do Capítulo 31: Scheduler G-M-P e memory model

Demonstracao de data race e sincronizacao com sync.Mutex + sync.WaitGroup.

## Como executar

```bash
cd codigo/cap31
go run .
go test -race ./...
go test -trace trace.out ./...
go tool trace trace.out
```
