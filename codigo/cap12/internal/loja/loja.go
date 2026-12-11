// Pacote loja modela um produto.
// É privado (internal): só este módulo importa.
package loja

// Produto representa um item do catálogo.
// Os campos são privados.
type Produto struct {
	nome  string
	preco float64
}

// NovoProduto cria um Produto preenchido.
func NovoProduto(nome string, preco float64) *Produto {
	return &Produto{nome: nome, preco: preco}
}

// Nome devolve o nome do produto.
// Método exportado para leitura controlada.
func (p *Produto) Nome() string {
	return p.nome
}

// Preco devolve o preço do produto.
// Método exportado para leitura controlada.
func (p *Produto) Preco() float64 {
	return p.preco
}
