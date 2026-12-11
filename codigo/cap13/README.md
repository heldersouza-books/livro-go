# Projeto do Capítulo 13: Cache genérico com expiração

Cache genérico (`Cache[K comparable, V any]`) seguro para concorrência com expiração por TTL.

## Como executar

```bash
cd codigo/cap13
go run .
```

## Como testar

```bash
go test -race ./...
```
