# Projeto do Capítulo 16: Worker pool para processar arquivos

Processa arquivos concorrentemente com um pool de workers, contando linhas de cada um.

## Como executar

```bash
cd codigo/cap16
go run .
go run . main.go go.mod README.md
```

## Como testar

```bash
go test -race ./...
```
