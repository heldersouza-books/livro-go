package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListaProdutos(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/produtos")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; quero 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q; quero application/json", ct)
	}
	corpo, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(corpo), "Teclado") {
		t.Errorf("corpo = %s; quero Teclado", corpo)
	}
}

func TestBuscaProduto(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	casos := []struct {
		caminho string
		status  int
	}{
		{"/produto/1", http.StatusOK},
		{"/produto/99", http.StatusNotFound},
		{"/produto/abc", http.StatusBadRequest},
	}
	for _, c := range casos {
		resp, err := http.Get(srv.URL + c.caminho)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != c.status {
			t.Errorf("GET %s: status = %d; quero %d",
				c.caminho, resp.StatusCode, c.status)
		}
	}
	resp, err := http.Post(srv.URL+"/produtos", "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST /produtos: status = %d; quero 405",
			resp.StatusCode)
	}
}
