package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetSucesso(t *testing.T) {
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			w.Write([]byte(`{"status":"ok"}`))
		}))
	defer servidor.Close()

	cliente := NovoClienteResiliente(
		NovoCircuitBreaker(3, 10*time.Second),
		NovoBulkhead(5))
	dados, err := cliente.Get(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(dados) != `{"status":"ok"}` {
		t.Fatalf("dados = %q, esperado "+
			`{"status":"ok"}`, dados)
	}
}

func TestGetFalha500TentaTresVezesEAbreCircuito(
	t *testing.T) {
	var chamadas atomic.Int32
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			chamadas.Add(1)
			w.WriteHeader(
				http.StatusInternalServerError)
		}))
	defer servidor.Close()

	circuit := NovoCircuitBreaker(
		3, 10*time.Second)
	cliente := NovoClienteResiliente(circuit,
		NovoBulkhead(1))
	_, err := cliente.Get(servidor.URL)
	if err == nil {
		t.Fatal("esperado erro do servidor")
	}
	if !strings.Contains(err.Error(),
		"erro do servidor: 500") {
		t.Fatalf("err = %v, esperado "+
			"erro do servidor: 500", err)
	}
	// As 3 tentativas precisam chegar ao
	// servidor: o slot do bulkhead tem de
	// ser liberado ao fim de cada tentativa,
	// não só no retorno de Get.
	if chamadas.Load() != 3 {
		t.Fatalf("chamadas = %d, esperado 3",
			chamadas.Load())
	}
	// O circuito abriu após 3 falhas: a
	// próxima chamada nem chega ao servidor.
	_, err = cliente.Get(servidor.URL)
	if err == nil ||
		!strings.Contains(err.Error(),
			"circuito aberto") {
		t.Fatalf("err = %v, esperado "+
			"circuito aberto", err)
	}
	if chamadas.Load() != 3 {
		t.Fatalf("chamadas = %d, esperado 3 "+
			"(circuito aberto não chama)",
			chamadas.Load())
	}
}

func TestBulkheadCheio(t *testing.T) {
	bulkhead := NovoBulkhead(1)
	if err := bulkhead.Acquirir(); err != nil {
		t.Fatal(err)
	}
	defer bulkhead.Liberar()

	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			w.Write([]byte("ok"))
		}))
	defer servidor.Close()

	cliente := NovoClienteResiliente(
		NovoCircuitBreaker(3, 10*time.Second),
		bulkhead)
	_, err := cliente.Get(servidor.URL)
	if err == nil ||
		!strings.Contains(err.Error(),
			"bulkhead cheio") {
		t.Fatalf("err = %v, esperado "+
			"bulkhead cheio", err)
	}
}

func TestCircuitBreakerMeioAberto(t *testing.T) {
	var falhas atomic.Int32
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			if falhas.Load() > 0 {
				w.Write([]byte("ok"))
				return
			}
			w.WriteHeader(
				http.StatusInternalServerError)
		}))
	defer servidor.Close()

	circuit := NovoCircuitBreaker(
		1, 2*time.Second)
	cliente := NovoClienteResiliente(circuit,
		NovoBulkhead(5))
	if _, err := cliente.Get(
		servidor.URL); err == nil {
		t.Fatal("esperado erro na 1a chamada")
	}
	// Circuito aberto: rejeita sem chamar.
	if _, err := cliente.Get(
		servidor.URL); err == nil ||
		!strings.Contains(err.Error(),
			"circuito aberto") {
		t.Fatalf("err = %v, esperado "+
			"circuito aberto", err)
	}
	// Após o timeout (maior que o backoff
	// total de 700 ms), o circuito fica
	// meio-aberto e a tentativa de teste
	// passa; com sucesso, fecha de novo.
	falhas.Add(1)
	time.Sleep(2100 * time.Millisecond)
	dados, err := cliente.Get(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(dados) != "ok" {
		t.Fatalf("dados = %q, esperado ok",
			dados)
	}
}

func TestGetNaoRepete4xx(t *testing.T) {
	var chamadas atomic.Int32
	servidor := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter,
			r *http.Request) {
			chamadas.Add(1)
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("nao encontrado"))
		}))
	defer servidor.Close()

	cliente := NovoClienteResiliente(
		NovoCircuitBreaker(3, 10*time.Second),
		NovoBulkhead(5))
	dados, err := cliente.Get(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}
	if chamadas.Load() != 1 {
		t.Fatalf("chamadas = %d, esperado 1 "+
			"(4xx não repete)", chamadas.Load())
	}
	if string(dados) != "nao encontrado" {
		t.Fatalf("dados = %q", dados)
	}
}
