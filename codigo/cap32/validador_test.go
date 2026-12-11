package reflectvalidator

import "testing"

func TestValidarCamposObrigatorios(t *testing.T) {
	tipoUsuario := struct {
		Nome       string `validate:"required"`
		Email      string `validate:"required"`
		Idade      int    `validate:"required"`
		Observacao string
	}{
		Nome:       "Ana",
		Email:      "",
		Idade:      30,
		Observacao: "",
	}

	v := NovoValidador()
	errs := v.Validar(tipoUsuario)

	if len(errs) != 1 {
		t.Fatalf("esperado 1 erro, obteve %d", len(errs))
	}
	if errs[0].Campo != "Email" {
		t.Errorf("esperado erro em Email, obteve %s",
			errs[0].Campo)
	}
}

func TestValidarNulo(t *testing.T) {
	v := NovoValidador()
	errs := v.Validar((*struct{ Nome string })(nil))
	if len(errs) != 1 {
		t.Fatalf("esperado 1 erro para ponteiro nulo, obteve %d",
			len(errs))
	}
}

func TestValidarNaoStruct(t *testing.T) {
	v := NovoValidador()
	errs := v.Validar(42)
	if len(errs) != 1 {
		t.Fatalf("esperado 1 erro para nao-struct, obteve %d",
			len(errs))
	}
}

func TestValidarCampoNaoExportadoIgnorado(t *testing.T) {
	tipo := struct {
		Nome  string `validate:"required"`
		senha string `validate:"required"`
	}{Nome: "Ana", senha: ""}
	v := NovoValidador()
	if errs := v.Validar(tipo); len(errs) != 0 {
		t.Fatalf("campo nao exportado deve ser ignorado: %v",
			errs)
	}
}

func BenchmarkValidar(b *testing.B) {
	v := NovoValidador()
	u := struct {
		Nome  string `validate:"required"`
		Email string `validate:"required"`
		Idade int    `validate:"required"`
	}{Nome: "Ana", Email: "ana@ex.com", Idade: 30}
	var errs []Erro
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		errs = v.Validar(u)
	}
	_ = errs
}

var resultadoDireto bool

func BenchmarkDireto(b *testing.B) {
	u := struct {
		Nome  string
		Email string
		Idade int
	}{Nome: "Ana", Email: "ana@ex.com", Idade: 30}
	for i := 0; i < b.N; i++ {
		resultadoDireto = u.Nome == "" ||
			u.Email == "" || u.Idade == 0
	}
}
