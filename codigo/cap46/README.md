# Projeto do Capítulo 46: Resiliência: retry, backoff, circuit breaker e bulkhead

Cliente HTTP com retry, circuit breaker e bulkhead.

## Como executar

```bash
cd codigo/cap46
go run .
go test ./...

# endpoint saudável
curl http://localhost:8080/chamar?url=http://localhost:8080/saudavel

# endpoint com falha (ativa circuit breaker após 3 tentativas)
for i in 1 2 3 4 5; do
  curl -s http://localhost:8080/chamar?url=http://localhost:8080/falha
  echo
done
```
