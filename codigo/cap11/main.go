package main

import (
	"errors"
	"fmt"
)

var (
	ErrSaldoInsuficiente  = errors.New("saldo insuficiente")
	ErrPagamentoRejeitado = errors.New(
		"pagamento rejeitado")
)

type Conta struct {
	Titular string
	Saldo   float64
}

func Pagar(c *Conta, valor float64) error {
	if valor <= 0 {
		return fmt.Errorf("valor invalido: %.2f", valor)
	}
	if c.Saldo < valor {
		return fmt.Errorf("%w: tem %.2f, pediu %.2f",
			ErrSaldoInsuficiente, c.Saldo, valor)
	}
	if valor > 10000 {
		return fmt.Errorf("%w: valor acima do limite",
			ErrPagamentoRejeitado)
	}
	c.Saldo -= valor
	return nil
}

func main() {
	c := &Conta{Titular: "Ana", Saldo: 500}
	err := Pagar(c, 700)
	if errors.Is(err, ErrSaldoInsuficiente) {
		fmt.Println("erro: saldo insuficiente")
		return
	}
	if errors.Is(err, ErrPagamentoRejeitado) {
		fmt.Println("erro: pagamento rejeitado")
		return
	}
	if err != nil {
		fmt.Println("erro:", err)
		return
	}
	fmt.Printf("pago. saldo restante: %.2f\n", c.Saldo)
}
