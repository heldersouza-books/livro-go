# Projeto do Capítulo 32: reflect, unsafe e cgo

Mini validador baseado em tags de struct com reflect, isolado e com teste.

## Como executar e testar

```bash
cd codigo/cap32
go run ./cmd/app
go test -v ./...
go test -bench . -benchmem -run '^$'
go vet ./...
```
