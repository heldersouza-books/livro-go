package padroes

import (
	"strings"
	"testing"
	"time"
)

func TestNovoClientePadrao(t *testing.T) {
	c := NovoCliente("https://api.exemplo.com")
	if c.timeout != 5*time.Second {
		t.Errorf("timeout %v, esperado 5s", c.timeout)
	}
	if c.retry != 0 {
		t.Errorf("retry %d, esperado 0", c.retry)
	}
	if c.endpoint != "https://api.exemplo.com" {
		t.Errorf("endpoint %q inesperado", c.endpoint)
	}
}

func TestNovoClienteComOpcoes(t *testing.T) {
	c := NovoCliente("https://api.exemplo.com",
		ComTimeout(10*time.Second), ComRetry(3))
	if c.timeout != 10*time.Second {
		t.Errorf("timeout %v, esperado 10s", c.timeout)
	}
	if c.retry != 3 {
		t.Errorf("retry %d, esperado 3", c.retry)
	}
}

func TestBuscarFormataURL(t *testing.T) {
	c := NovoCliente("https://api.exemplo.com",
		ComTimeout(10*time.Second), ComRetry(3))
	resultado := c.Buscar("/api/dado-1")
	esperado := "https://api.exemplo.com/api/dado-1" +
		" (timeout=10s, retry=3)"
	if resultado != esperado {
		t.Fatalf("obteve %q, esperado %q", resultado, esperado)
	}
	if !strings.Contains(resultado, "dado-1") {
		t.Errorf("resultado %q sem o caminho", resultado)
	}
}
