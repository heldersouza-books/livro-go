# Projeto do Capítulo 48: Segurança avançada

mTLS entre serviços, varredura de vulnerabilidades com govulncheck, segredos via variáveis de ambiente.

## Como executar

Requer certificados (OpenSSL):

```bash
cd codigo/cap48

# gerar certificados para teste
# (o certificado do servidor precisa do SAN DNS:localhost;
#  sem ele, o Go recusa o certificado por CN legado)
openssl req -x509 -newkey rsa:4096 -keyout ca.key -out ca.crt -days 365 -nodes -subj "/CN=CA"
openssl req -newkey rsa:2048 -nodes -keyout server.key -out server.csr -subj "/CN=localhost" -addext "subjectAltName=DNS:localhost"
openssl x509 -req -in server.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt -days 365 -copy_extensions copy
openssl req -newkey rsa:2048 -nodes -keyout client.key -out client.csr -subj "/CN=cliente"
openssl x509 -req -in client.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt -days 365

go run .
```

Os caminhos dos certificados e a porta podem vir de variáveis de ambiente (`CA_CERT`, `SERVER_CERT`, `SERVER_KEY`, `CLIENT_CERT`, `CLIENT_KEY`, `PORT`).

## Como validar

```bash
go build ./... && go vet ./...
govulncheck ./...
```
