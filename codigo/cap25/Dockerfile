# Estagio de compilacao
FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./cmd/app

# Estagio final (imagem leve)
FROM alpine:3.19
WORKDIR /app
COPY --from=builder /src/app /app
ENV PORT=8080
EXPOSE 8080
CMD ["./app"]
