# Projeto do Capítulo 26: Performance e profiling (pprof)

Diagnostica e otimiza um gargalo de concatenacao de strings com pprof e benchstat.

## Como executar o servico (expoe pprof em :8080)

```bash
cd codigo/cap26
go run .
curl http://localhost:8080/debug/pprof/profile?seconds=10 > cpu.pb
go tool pprof -top cpu.pb
```

## Como comparar com benchstat

```bash
go test -bench . -benchmem -run '^$' -count=6 > medido.txt
benchstat antes.txt medido.txt
```

`antes.txt` e `depois.txt` são as capturas feitas na máquina do autor (AMD Ryzen 5 4600G, Go 1.27.5).

(requer `benchstat` instalado: `go install golang.org/x/perf/cmd/benchstat@latest`)
