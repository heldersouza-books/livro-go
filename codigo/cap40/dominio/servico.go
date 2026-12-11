package dominio

type ServicoPagamento struct{}

func (s ServicoPagamento) CalcularTaxa(
	valor Valor,
	percentual float64,
) Valor {
	return Valor(float64(valor) * percentual / 100)
}
