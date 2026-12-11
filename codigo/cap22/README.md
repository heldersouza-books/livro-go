# Projeto do Capítulo 22: Login com JWT e hash de senha

Cadastro e login com bcrypt + JWT HS256, rotas protegidas por middleware.

## Como executar

Requer rede para baixar github.com/golang-jwt/jwt/v5 e golang.org/x/crypto.

```bash
cd codigo/cap22
export JWT_SECRET="minha-chave-secreta-de-teste"
go mod tidy
go run .
```

## Como testar

```bash
go test -race ./...
```
