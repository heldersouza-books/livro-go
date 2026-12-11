package http

import (
	"encoding/json"
	"net/http"

	"exemplo/hexagonal/casouso"
	"exemplo/hexagonal/dominio"
)

type Servidor struct {
	CriarPedido casouso.CriarPedido
}

func (s Servidor) CriarPedidoHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		http.Error(w, "metodo nao permitido",
			http.StatusMethodNotAllowed)
		return
	}
	var p dominio.Pedido
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "json invalido", http.StatusBadRequest)
		return
	}
	resultado, err := s.CriarPedido.Executar(p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resultado)
}
