package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func escrever(t *testing.T, dir, nome, conteudo string) string {
	t.Helper()
	caminho := filepath.Join(dir, nome)
	if err := os.WriteFile(caminho, []byte(conteudo), 0644); err != nil {
		t.Fatal(err)
	}
	return caminho
}

func TestContarLinhas(t *testing.T) {
	dir := t.TempDir()
	if got := contarLinhas(escrever(t, dir, "a.txt", "um\ndois\ntres\n")); got != 3 {
		t.Errorf("contarLinhas = %d; quero 3", got)
	}
	if got := contarLinhas(escrever(t, dir, "vazio.txt", "")); got != 0 {
		t.Errorf("contarLinhas(vazio) = %d; quero 0", got)
	}
	if got := contarLinhas(filepath.Join(dir, "nao-existe.txt")); got != -1 {
		t.Errorf("contarLinhas(inexistente) = %d; quero -1", got)
	}
	// Linha acima de 64 KB: o scanner falha e a
	// contagem não pode sair silenciosamente errada.
	longa := strings.Repeat("x", 70*1024) + "\n"
	if got := contarLinhas(escrever(t, dir, "longa.txt", longa)); got != -1 {
		t.Errorf("contarLinhas(linha longa) = %d; quero -1", got)
	}
}

func TestWorker(t *testing.T) {
	dir := t.TempDir()
	arquivo := escrever(t, dir, "a.txt", "um\ndois\n")
	jobs := make(chan string, 1)
	results := make(chan Resultado, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go worker(jobs, results, &wg)
	jobs <- arquivo
	close(jobs)
	wg.Wait()
	close(results)
	r, ok := <-results
	if !ok {
		t.Fatal("nenhum resultado recebido")
	}
	if r.Caminho != arquivo || r.Linhas != 2 {
		t.Errorf("resultado = %+v; quero 2 linhas", r)
	}
}
