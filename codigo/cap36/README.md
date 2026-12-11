# Projeto do Capítulo 36: sync/atomic, sync.Pool e singleflight

Demonstracao de contador atomico, pool de objetos e deduplicacao de chamadas com singleflight.

## Como executar

```bash
cd codigo/cap36
go run .
```

## Como testar

```bash
go test -v ./...
go test -race ./...
go test -bench . -benchmem -run '^$'
```

## Resultado esperado

```
contador final: 1000
tamanho do buffer do pool: 1024
[singleflight] resultado compartilhado para chave-A
[singleflight] resultado compartilhado para chave-A
resultado 1: valor-de-chave-A, resultado 2: valor-de-chave-A
```
