# Projeto do Capítulo 29: Memória, stack, heap e escape analysis

Elimina alocacoes em caminho crítico comparando concatenacao com + vs strings.Builder, medição com -benchmem e -gcflags="-m".

## Como executar e medir

```bash
cd codigo/cap29

# o que escapa para o heap?
go build -gcflags="-m" ./...

# benchmark com medição de alocacao
go test -bench . -benchmem -run '^$'
```
