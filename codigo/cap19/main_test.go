package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// novoServidor cria uma API com 3 pedidos.
func novoServidor(t *testing.T) *httptest.Server {
	t.Helper()
	repo := NovoRepositorio()
	repo.Criar(Pedido{Cliente: "Ana",
		Valor: 199.90, Status: "novo"})
	repo.Criar(Pedido{Cliente: "Bruno",
		Valor: 89.90, Status: "novo"})
	repo.Criar(Pedido{Cliente: "Carla",
		Valor: 899.00, Status: "pago"})
	return httptest.NewServer(novoHandler(repo))
}

func TestListarPedidos(t *testing.T) {
	srv := novoServidor(t)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/pedidos?limit=2")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d; quero 200", resp.StatusCode)
	}
	corpo, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(corpo), "Ana") ||
		!strings.Contains(string(corpo), "Bruno") {
		t.Errorf("corpo = %s; quero Ana e Bruno", corpo)
	}
	if strings.Contains(string(corpo), "Carla") {
		t.Errorf("corpo = %s; nao quero Carla", corpo)
	}
}

func TestListarPaginacao(t *testing.T) {
	srv := novoServidor(t)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/pedidos?limit=1&offset=1")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	corpo, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(corpo), "Bruno") {
		t.Errorf("corpo = %s; quero Bruno", corpo)
	}
}

func TestBuscarPedido(t *testing.T) {
	srv := novoServidor(t)
	defer srv.Close()
	casos := []struct {
		caminho string
		status  int
	}{
		{"/pedidos/1", http.StatusOK},
		{"/pedidos/99", http.StatusNotFound},
		{"/pedidos/abc", http.StatusBadRequest},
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
}

func TestCriarPedido(t *testing.T) {
	srv := novoServidor(t)
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/pedidos",
		"application/json",
		strings.NewReader(`{"cliente":"Dan","valor":50}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d; quero 201", resp.StatusCode)
	}
	corpo, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(corpo), `"id":4`) {
		t.Errorf("corpo = %s; quero id 4", corpo)
	}
	resp2, err := http.Post(srv.URL+"/pedidos",
		"application/json",
		strings.NewReader(`{"cliente":"","valor":0}`))
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d; quero 400", resp2.StatusCode)
	}
}

func TestAtualizarERemoverPedido(t *testing.T) {
	srv := novoServidor(t)
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodPut,
		srv.URL+"/pedidos/1",
		strings.NewReader(`{"cliente":"Ana","valor":150}`))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("PUT: status = %d; quero 200", resp.StatusCode)
	}
	req, _ = http.NewRequest(http.MethodPut,
		srv.URL+"/pedidos/1",
		strings.NewReader(`{"cliente":"","valor":0}`))
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("PUT invalido: status = %d; quero 400",
			resp.StatusCode)
	}
	req, _ = http.NewRequest(http.MethodDelete,
		srv.URL+"/pedidos/2", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("DELETE: status = %d; quero 204",
			resp.StatusCode)
	}
	resp, err = http.Get(srv.URL + "/pedidos/2")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET apos DELETE: status = %d; quero 404",
			resp.StatusCode)
	}
}

func TestMetodoNaoPermitido(t *testing.T) {
	srv := novoServidor(t)
	defer srv.Close()
	req, _ := http.NewRequest(http.MethodPatch,
		srv.URL+"/pedidos/1", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("PATCH: status = %d; quero 405",
			resp.StatusCode)
	}
}

func TestRecovery(t *testing.T) {
	panico := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			panic("boom")
		})
	srv := httptest.NewServer(recovery(panico))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d; quero 500", resp.StatusCode)
	}
}

func TestRepositorioListar(t *testing.T) {
	repo := NovoRepositorio()
	repo.Criar(Pedido{Cliente: "B", Valor: 1})
	repo.Criar(Pedido{Cliente: "A", Valor: 2})
	lista := repo.Listar(1, 1)
	if len(lista) != 1 || lista[0].Cliente != "A" {
		t.Errorf("Listar(1, 1) = %v; quero [A]", lista)
	}
}
