# Projeto do Capítulo 53: Projeto final integrador

Plataforma de pedidos distribuída com 3 microsserviços (pedidos, pagamento e estoque), cada um com endpoint HTTP e tracing OpenTelemetry. O `docker-compose.yml` sobe os três serviços; NATS, Redis e os manifests Kubernetes são a extensão proposta no Desafio.

## Como executar

```bash
cd codigo/cap53

# testes de cada serviço (sem Docker; cada serviço é um módulo)
for s in servico-pedidos servico-pagamento servico-estoque; do (cd $s && go test -race ./...); done

# subir com docker compose
docker compose up --build

# testar (em outro terminal)
curl -X POST http://localhost:8080/pedido -d '{"cliente":"Ana","valor":199.90}'
curl -X POST http://localhost:8081/processar-pagamento
curl -X POST http://localhost:8082/reservar-estoque
```

Sem um OpenTelemetry Collector, os serviços iniciam normalmente e os traces são descartados; o `Shutdown` do tracer aguarda o timeout de exportação (cerca de 10 s) quando há spans pendentes.
