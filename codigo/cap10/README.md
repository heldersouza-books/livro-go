# Projeto do Capítulo 10: Notificador plugável

CLI que envia uma mensagem por `email`, `sms`, `slack` ou por todos os canais (`all`). Demonstra uma interface `Notificador` com três implementações e um `Dispatcher` que recebe a interface.

## Como executar

```bash
go run .            # mostra o uso dos subcomandos
go run . email ana@exemplo.com "Pedido confirmado"
go run . sms 11999999999 "Pedido confirmado"
go run . all ana@exemplo.com "Pedido confirmado"
```

## Como testar

```bash
go test ./...
```
