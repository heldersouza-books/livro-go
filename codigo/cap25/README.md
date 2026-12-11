# Projeto do Capítulo 25: Docker multi-stage e CI/CD

Servico Go com imagem Docker multi-stage, docker-compose e pipeline de CI.

## Como executar

Requer Docker instalado.

```bash
cd codigo/cap25
docker build -t servigo:latest .
docker run --rm -p 8080:8080 servigo:latest
curl http://localhost:8080/health
```

Ou com compose:

```bash
docker compose up --build
curl http://localhost:8080/health
docker compose down
```

## Como testar

```bash
go test ./...
```
