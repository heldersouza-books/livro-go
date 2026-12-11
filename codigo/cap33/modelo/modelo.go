//go:generate go run ../cmd/gerador .

package modelo

type Usuario struct {
	Nome  string
	Email string
}

type Pedido struct {
	ID     int
	Valor  float64
	Status string
}
