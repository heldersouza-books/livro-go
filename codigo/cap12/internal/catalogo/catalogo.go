// Pacote catalogo gerencia a coleção
// de produtos. É privado (internal).
package catalogo

import "exemplo/catalogo/internal/loja"

// Catalogo guarda a lista de produtos.
type Catalogo struct {
	produtos []*loja.Produto
}

// NovoCatalogo cria um catálogo vazio.
func NovoCatalogo() *Catalogo {
	return &Catalogo{}
}

// Adicionar inclui um produto no catálogo.
func (c *Catalogo) Adicionar(p *loja.Produto) {
	c.produtos = append(c.produtos, p)
}

// Listar devolve uma cópia de todos os
// produtos, para proteger o estado interno.
func (c *Catalogo) Listar() []*loja.Produto {
	return append([]*loja.Produto(nil), c.produtos...)
}

// Buscar procura um produto pelo nome
// (case-sensitive).
func (c *Catalogo) Buscar(nome string) *loja.Produto {
	for _, p := range c.produtos {
		if p.Nome() == nome {
			return p
		}
	}
	return nil
}
