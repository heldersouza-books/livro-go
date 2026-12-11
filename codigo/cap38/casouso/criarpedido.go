package casouso

import "exemplo/hexagonal/dominio"

type CriarPedido struct {
	Repo dominio.Repositorio
}

func (c CriarPedido) Executar(
	p dominio.Pedido,
) (dominio.Pedido, error) {
	p.Status = "criado"
	resultado, err := c.Repo.Salvar(p)
	if err != nil {
		return dominio.Pedido{}, err
	}
	return resultado, nil
}
