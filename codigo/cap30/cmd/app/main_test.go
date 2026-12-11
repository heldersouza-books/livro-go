package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAlocacaoCarga(t *testing.T) {
	for i := 0; i < 100; i++ {
		req := httptest.NewRequest(http.MethodGet,
			"/alocar", nil)
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("esperado 200, obteve %d", rec.Code)
		}
	}
}
