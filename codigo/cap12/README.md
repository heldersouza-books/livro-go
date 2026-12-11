# Projeto do Capítulo 12: Catálogo de produtos em `cmd/` e `internal/`

Organização de um módulo Go separando o ponto de entrada (`cmd/app`) da lógica de negócio privada (`internal/`).

## Estrutura

```
codigo/cap12/
├── go.mod
├── internal/loja/loja.go
├── internal/catalogo/catalogo.go
└── cmd/app/main.go
```

## Como executar

```bash
cd codigo/cap12
go run ./cmd/app
```

## Como testar

```bash
go test ./...
```
