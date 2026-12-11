# Projeto do Capítulo 45: Consistência entre serviços (sagas)

Saga de pedido → pagamento → estoque com compensação.

## Como executar

```bash
cd codigo/cap45
go run .
go test ./...
```

## Resultado esperado

Saga 1 (sucesso): estado `concluída`.
Saga 2 (falha): pagamento recusa, compensação libera o estoque reservado (1 Monitor), estado `compensada`.
