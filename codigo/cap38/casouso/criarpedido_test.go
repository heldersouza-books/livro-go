package casouso

import (
	"errors"
	"testing"

	"exemplo/hexagonal/dominio"
)

type repositorioFalso struct {
	pedido  dominio.Pedido
	err     error
	proximo int
}

func (r *repositorioFalso) Salvar(
	p dominio.Pedido,
) (dominio.Pedido, error) {
	if r.err != nil {
		return dominio.Pedido{}, r.err
	}
	r.proximo++
	p.ID = r.proximo
	r.pedido = p
	return p, nil
}

func (r *repositorioFalso) Buscar(
	id int,
) (dominio.Pedido, bool) {
	return dominio.Pedido{}, false
}

func TestCriarPedidoSucesso(t *testing.T) {
	repo := &repositorioFalso{}
	cp := CriarPedido{Repo: repo}
	p := dominio.Pedido{Cliente: "Ana", Valor: 199.90}

	resultado, err := cp.Executar(p)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if resultado.Status != "criado" {
		t.Errorf("status esperado 'criado', obteve %q",
			resultado.Status)
	}
	if resultado.ID != 1 {
		t.Errorf("id esperado 1, obteve %d", resultado.ID)
	}
	if repo.pedido.ID != 1 {
		t.Errorf("repositorio id esperado 1, obteve %d",
			repo.pedido.ID)
	}
}

func TestCriarPedidoErro(t *testing.T) {
	repo := &repositorioFalso{
		err: errors.New("banco indisponível"),
	}
	cp := CriarPedido{Repo: repo}
	p := dominio.Pedido{Cliente: "Ana", Valor: 199.90}

	_, err := cp.Executar(p)
	if err == nil {
		t.Fatal("esperado erro, obteve nil")
	}
	if err.Error() != "banco indisponível" {
		t.Errorf("erro esperado 'banco indisponível', obteve %q",
			err.Error())
	}
}
