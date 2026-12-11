package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const csvValido = "id,cliente,itens,valor\n1,Ana,teclado,199.90\n2,Bio,mouse;teclado,289.80\n"

func TestImportarValido(t *testing.T) {
	dir := t.TempDir()
	entrada := filepath.Join(dir, "pedidos.csv")
	saida := filepath.Join(dir, "saida.json")
	if err := os.WriteFile(entrada, []byte(csvValido), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Importar(entrada, saida); err != nil {
		t.Fatalf("Importar = %v; quero nil", err)
	}
	got, err := os.ReadFile(saida)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	for _, want := range []string{`"cliente": "Ana"`, `"mouse"`, `"teclado"`, `"valor": 289.8`} {
		if !strings.Contains(s, want) {
			t.Errorf("saida.json não contém %s:\n%s", want, s)
		}
	}
	if strings.Contains(s, `"mouse;teclado"`) {
		t.Error("itens não foram separados por ';'")
	}
}

func TestImportarArquivoInexistente(t *testing.T) {
	dir := t.TempDir()
	err := Importar(filepath.Join(dir, "nao-existe.csv"), filepath.Join(dir, "s.json"))
	if err == nil {
		t.Error("Importar(arquivo inexistente) = nil; quero erro")
	}
}

func TestImportarIDInvalido(t *testing.T) {
	dir := t.TempDir()
	entrada := filepath.Join(dir, "pedidos.csv")
	saida := filepath.Join(dir, "saida.json")
	os.WriteFile(entrada, []byte("id,cliente,itens,valor\nx,Ana,teclado,199.90\n"), 0644)
	err := Importar(entrada, saida)
	if err == nil || !strings.Contains(err.Error(), "linha 2") {
		t.Errorf("Importar = %v; quero erro com 'linha 2'", err)
	}
}

func TestImportarSoCabecalho(t *testing.T) {
	dir := t.TempDir()
	entrada := filepath.Join(dir, "pedidos.csv")
	saida := filepath.Join(dir, "saida.json")
	os.WriteFile(entrada, []byte("id,cliente,itens,valor\n"), 0644)
	if err := Importar(entrada, saida); err == nil {
		t.Error("Importar(só cabeçalho) = nil; quero erro")
	}
}
