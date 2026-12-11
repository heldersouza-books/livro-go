# Projeto do Capítulo 8: Cadastro de produtos e estoque

CLI que cadastra produtos e controla estoque (`add`, `list`, `find`, `sell`, `restock`). Mostra `struct`, métodos com receptor de valor e de ponteiro, e uma coleção de produtos em memória.

## Como executar

```bash
go run .            # mostra o uso dos subcomandos
go run . list
go run . find P001
go run . sell P001 2
go run . restock P001 5
```

## Como testar

```bash
go test ./...
```
