# Projeto do Capítulo 34: Pipeline ETL com fan-out/fan-in e errgroup

Processamento paralelo de registros com cancelamento e propagação de erros.

## Como executar

```bash
cd codigo/cap34
go run .
```

## Como testar

```bash
go test -v ./...
go test -race ./...
```

## Resultado esperado

```
registro 3: erro valor invalido
total: 140.00 (erros: 1)
```
