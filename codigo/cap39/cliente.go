package padroes

import (
	"fmt"
	"time"
)

type ClienteHTTP struct {
	endpoint string
	timeout  time.Duration
	retry    int
}

type Opcao func(*ClienteHTTP)

func ComTimeout(t time.Duration) Opcao {
	return func(c *ClienteHTTP) { c.timeout = t }
}

func ComRetry(n int) Opcao {
	return func(c *ClienteHTTP) { c.retry = n }
}

func NovoCliente(
	endpoint string,
	opcoes ...Opcao,
) *ClienteHTTP {
	c := &ClienteHTTP{
		endpoint: endpoint,
		timeout:  5 * time.Second,
		retry:    0,
	}
	for _, op := range opcoes {
		op(c)
	}
	return c
}

func (c *ClienteHTTP) Buscar(path string) string {
	return fmt.Sprintf("%s%s (timeout=%v, retry=%d)",
		c.endpoint, path, c.timeout, c.retry)
}
