//go:build producao

package feat

import "testing"

func TestAtivo(t *testing.T) {
	if !Ativo() {
		t.Fatal("esperado Ativo() == true com a tag producao")
	}
}
