# Projeto do Capítulo 24: Ferramenta de operações com subcomandos

CLI com subcomandos (version, status, echo, operacao) usando a biblioteca padrão flag.

## Como executar

```bash
cd codigo/cap24
go run . version
go run . status -detalhado
go run . echo -n 3 "ola"
go run . operacao 10 5 '*'
```

## Como testar

```bash
go test -race ./...
```
