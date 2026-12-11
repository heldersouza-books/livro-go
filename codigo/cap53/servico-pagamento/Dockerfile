FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o servidor ./main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /src/servidor /app/servidor
ENV PORT=8081
EXPOSE 8081
CMD ["./servidor"]
