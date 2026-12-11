# Projeto do Capítulo 47: Observabilidade distribuída com OpenTelemetry

Dois serviços Go instrumentados com OpenTelemetry — tracing distribuído com propagação de trace ID.

## Como executar

Requer OpenTelemetry Collector (ver Apêndice J) para visualização completa dos traces. Sem coletor, os spans são descartados; os logs com `trace_id` continuam no stdout.

```bash
cd codigo/cap47

# servico A (cada servico tem seu proprio go.mod)
(cd servico_a && go run .) &

# servico B
(cd servico_b && go run .) &

# fazer requisicao
curl http://localhost:8081/processar

# comparar o trace_id nos logs dos dois servicos
```

## Como validar

```bash
cd codigo/cap47/servico_a && go build ./... && go vet ./...
cd codigo/cap47/servico_b && go build ./... && go vet ./...
```
