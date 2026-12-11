# Projeto do Capítulo 15: Suíte de testes do módulo de pedidos

Testes unitários (tabulares), benchmarks e fuzzing para ValidaCPF, CalculaFrete e AplicaDesconto.

## Como executar

```bash
cd codigo/cap15
go test ./...
go test -v ./...
go test -cover ./...
go test -bench . -benchmem
go test -fuzz FuzzValidaCPF -fuzztime 10s
```
