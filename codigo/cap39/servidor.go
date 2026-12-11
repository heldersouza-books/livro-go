package padroes

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Repositorio interface {
	Buscar(id int) string
}

type RepositorioMemoria struct{}

func (r *RepositorioMemoria) Buscar(id int) string {
	return fmt.Sprintf("dado-%d", id)
}

type Servidor struct {
	cliente     *ClienteHTTP
	repositorio Repositorio
	token       string
}

func NovoServidor(
	cliente *ClienteHTTP,
	repositorio Repositorio,
	token string,
) *Servidor {
	return &Servidor{
		cliente:     cliente,
		repositorio: repositorio,
		token:       token,
	}
}

func (s *Servidor) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/dados/", s.buscarDados)
	return LogMiddleware(AuthMiddleware(s.token, mux))
}

func (s *Servidor) buscarDados(
	w http.ResponseWriter,
	r *http.Request,
) {
	idStr := strings.TrimPrefix(r.URL.Path, "/dados/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "id invalido",
			http.StatusBadRequest)
		return
	}
	dado := s.repositorio.Buscar(id)
	resultado := s.cliente.Buscar("/api/" + dado)
	fmt.Fprintln(w, resultado)
}
