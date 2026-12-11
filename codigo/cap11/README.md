# Projeto do Capítulo 11: Processador de pagamentos

Programa que tenta pagamentos em uma conta com saldo e distingue falhas por erros tipados. Demonstra `errors.New`, `fmt.Errorf` com `%w`, `errors.Is` e decisões diferentes conforme a causa.

## Como executar

```bash
go run .
```

Saída esperada: `erro: saldo insuficiente`.

## Como testar

```bash
go test ./...
```
