# Projeto do Capítulo 28: Do código ao binário

CLI que imprime versão, metadados de build e ambiente. Usa ldflags, build tags e CGO_ENABLED=0.

## Como executar

```bash
cd codigo/cap28
go build -o app ./cmd/app
./app

go build -ldflags "-X main.versao=1.2.3 -X main.dataBuild=2026-12-09 -w -s" -o app-enxuto ./cmd/app
./app-enxuto
ls -lh app app-enxuto

go build -tags producao -o app-producao ./cmd/app
./app-producao feat

go test ./...
go test -tags producao ./...
```
