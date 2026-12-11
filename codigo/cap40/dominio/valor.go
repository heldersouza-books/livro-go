package dominio

import "fmt"

type Valor float64

func (v Valor) Adicionar(outro Valor) Valor {
	return v + outro
}

func (v Valor) Multiplicar(q int) Valor {
	return v * Valor(q)
}

func (v Valor) String() string {
	return fmt.Sprintf("%.2f", v)
}
