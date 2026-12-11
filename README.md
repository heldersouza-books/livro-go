# livro-go

Código de apoio do livro *Go do Primeiro Programa aos Sistemas Distribuídos*.

Cada capítulo tem seu próprio módulo em `codigo/capNN/`, com `go.mod` e `README.md`.
O número do diretório é o número do capítulo no livro (1 a 53).

## Como executar

```bash
cd codigo/cap07
go run .
go test ./...
```

Requisitos e laboratório local: veja o Apêndice A (instalação), o Apêndice B (comandos)
e o Apêndice J (Docker Compose e cluster local) do livro.
