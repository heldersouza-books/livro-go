# Projeto do Capítulo 38: Arquitetura hexagonal

Serviço de pedidos com portas e adaptadores, dominio isolado e injeção de dependência.

## Como executar

```bash
cd codigo/cap38
go run .
curl -s -X POST http://localhost:8080/pedidos -d '{"cliente":"Ana","valor":199.90}'
# resposta: {"id":1,"cliente":"Ana","valor":199.9,"status":"criado"}
```

## Como testar

```bash
go test ./...
go test -v ./casouso/... ./adaptador/...
```
