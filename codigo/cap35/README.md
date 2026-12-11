# Projeto do Capítulo 35: Rate limiting, backpressure e shutdown gracioso

Gateway com token bucket, controle de backpressure e desligamento gracioso.

## Como executar

```bash
cd codigo/cap35
go run .
for i in $(seq 1 10); do curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/processar; done
# rajada rapida: 3 com 200 (burst 3), depois 429;
# em loop sequencial o balde repoe tokens e mais requisicoes passam
```

## Como validar

```bash
gofmt -w .
go vet ./...
go build ./...
```
