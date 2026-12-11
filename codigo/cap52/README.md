# Projeto do Capítulo 52: Otimização guiada por profile (PGO)

Diagnostica e otimiza um gargalo de concatenação de strings com pprof, benchstat e PGO.

## Como executar e medir

```bash
cd codigo/cap52

# instalar o benchstat (uma vez)
go install golang.org/x/perf/cmd/benchstat@latest

# benchmark antes
go test -bench . -benchmem -run '^$' -count=5 > antes.txt

# coletar perfil de CPU
go test -cpuprofile cpu.pb -bench . -run '^$'

# salvar o perfil como default.pgo: o go test passa
# a usá-lo automaticamente nos benchmarks seguintes
cp cpu.pb default.pgo

# benchmark depois (com PGO)
go test -bench . -benchmem -run '^$' -count=5 > depois.txt

# comparar com benchstat
benchstat antes.txt depois.txt

# compilar o binário com PGO
go build -pgo=default.pgo .
```
