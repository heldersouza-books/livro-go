package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestConsultarOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ola"))
	}))
	defer srv.Close()
	status, corpo, err := consultar(srv.URL)
	if err != nil {
		t.Fatalf("consultar = %v; quero nil", err)
	}
	if status != http.StatusOK || corpo != "ola" {
		t.Errorf("consultar = %d, %q; quero 200, ola", status, corpo)
	}
}

func TestConsultarStatus500(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	status, _, err := consultar(srv.URL)
	if err != nil {
		t.Fatalf("consultar = %v; quero nil", err)
	}
	if status != http.StatusInternalServerError {
		t.Errorf("status = %d; quero 500", status)
	}
}

func TestConsultarURLInvalida(t *testing.T) {
	_, _, err := consultar("://invalida")
	if err == nil || !strings.Contains(err.Error(), "erro na requisicao") {
		t.Errorf("consultar = %v; quero erro de requisicao", err)
	}
}
