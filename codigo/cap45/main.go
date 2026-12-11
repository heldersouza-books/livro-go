package main

import "fmt"

func main() {
	o := NovoOrquestrador()

	fmt.Println("=== Saga 1: sucesso ===")
	saga1, err := o.ExecutarSaga(1, "Ana",
		199.90, "Teclado", 1)
	if err != nil {
		fmt.Printf("erro: %v\n", err)
	} else {
		mostrar(saga1)
	}

	fmt.Println("\n=== Saga 2: falha (valor > 1000) ===")
	saga2, err := o.ExecutarSaga(2, "Bruno",
		5000.00, "Monitor", 1)
	if err != nil {
		fmt.Printf("erro: %v\n", err)
	} else {
		mostrar(saga2)
	}
}

func mostrar(saga *Saga) {
	fmt.Printf("saga %d: %s (etapa: %s)\n",
		saga.ID, saga.Estado, saga.EtapaAtual)
	if saga.Erro != "" {
		fmt.Printf("erro da saga: %s\n", saga.Erro)
	}
}
