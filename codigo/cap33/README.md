# Projeto do Capítulo 33: Geração de código (go generate, go/ast)

Gerador de métodos String() a partir de AST, acionado por go generate.

## Como executar e gerar

```bash
cd codigo/cap33

# gerar codigo
go generate ./modelo/

# inspecionar gerado
cat modelo/stringer_generated.go

# validar compilacao e executar
go build ./...
go run ./cmd/app
```
