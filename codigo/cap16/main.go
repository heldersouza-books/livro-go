package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

type Resultado struct {
	Caminho string
	Linhas  int
}

func worker(
	jobs <-chan string, results chan<- Resultado,
	wg *sync.WaitGroup) {
	defer wg.Done()
	for caminho := range jobs {
		n := contarLinhas(caminho)
		results <- Resultado{Caminho: caminho, Linhas: n}
	}
}

func contarLinhas(caminho string) int {
	arquivo, err := os.Open(caminho)
	if err != nil {
		return -1
	}
	defer arquivo.Close()
	scanner := bufio.NewScanner(arquivo)
	n := 0
	for scanner.Scan() {
		n++
	}
	// Linha acima de 64 KB faz o scanner parar;
	// sem checar o erro, a contagem sairia errada.
	if err := scanner.Err(); err != nil {
		return -1
	}
	return n
}

func main() {
	arquivos := []string{"main.go", "go.mod"}
	if len(os.Args) > 1 {
		arquivos = os.Args[1:]
	}

	jobs := make(chan string, len(arquivos))
	results := make(chan Resultado, len(arquivos))
	var wg sync.WaitGroup

	const workers = 3
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	go func() {
		for _, a := range arquivos {
			jobs <- a
		}
		close(jobs)
	}()

	wg.Wait()
	close(results)

	total := 0
	for r := range results {
		fmt.Printf("%s: %d linhas\n", r.Caminho, r.Linhas)
		if r.Linhas >= 0 {
			total += r.Linhas
		}
	}
	fmt.Printf("Total: %d linhas\n", total)
}
