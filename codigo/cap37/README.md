# Projeto do Capítulo 37: Diagnosticando concorrência

Demonstração de goroutine leak, deadlock e race condition com ferramentas de diagnóstico.

## Como executar

```bash
cd codigo/cap37
go run .
```

## Como diagnosticar

```bash
# detectar race condition
go test -race ./...

# rastrear execucao
go test -trace trace.out ./...
go tool trace trace.out

# testar o deadlock: descomente as duas linhas em main.go
# (causarDeadlock() e select {}) e rode go run .
# O programa termina com: fatal error: all goroutines
# are asleep - deadlock!
```

> **Nota:** `go test -race ./...` falha de propósito: o teste
> `TestRaceContador` contém uma condição de corrida para o
> detector acusar (ver seção 6 do capítulo).
