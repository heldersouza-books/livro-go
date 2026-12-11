package pedidos

import "testing"

func TestValidaCPF(t *testing.T) {
	casos := []struct {
		nome string
		cpf  string
		quer bool
	}{
		{"valido", "111.444.777-35", true},
		{"valido-sem-formatacao", "11144477735", true},
		{"invalido-curto", "123", false},
		{"invalido-vazio", "", false},
		{"todos-iguais", "11111111111", false},
		{"com-texto", "abc.def.ghi-jk", false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := ValidaCPF(c.cpf); got != c.quer {
				t.Errorf("ValidaCPF(%q) = %v; quero %v",
					c.cpf, got, c.quer)
			}
		})
	}
}

// quaseIgual compara floats com tolerância,
// como pede o Erro 5 da seção 5.
func quaseIgual(a, b float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff < 0.001
}

func TestCalculaFrete(t *testing.T) {
	got := CalculaFrete(10, 100)
	if !quaseIgual(got, 15.0) {
		t.Errorf("CalculaFrete(10,100) = %f; quero 15", got)
	}
	if got := CalculaFrete(-1, 100); !quaseIgual(got, 0) {
		t.Errorf("CalculaFrete(-1,100) = %f; quero 0", got)
	}
}

func TestAplicaDesconto(t *testing.T) {
	t.Run("desconto-normal", func(t *testing.T) {
		if got := AplicaDesconto(100, 20); !quaseIgual(got, 80) {
			t.Errorf("AplicaDesconto(100,20) = %f; quero 80", got)
		}
	})
	t.Run("percentual-invalido", func(t *testing.T) {
		got := AplicaDesconto(100, 110)
		if !quaseIgual(got, 100) {
			t.Errorf("AplicaDesconto(100,110) = %f; quero 100", got)
		}
	})
}

// resultadoFrete é um sink: impede o
// compilador de eliminar a chamada. Os
// argumentos são variáveis (não constantes)
// para não serem pré-calculados.
var (
	resultadoFrete float64
	pesoBench      = 10.5
	distBench      = 100.0
)

func BenchmarkCalculaFrete(b *testing.B) {
	var r float64
	for i := 0; i < b.N; i++ {
		r = CalculaFrete(pesoBench, distBench)
	}
	resultadoFrete = r
}

func FuzzValidaCPF(f *testing.F) {
	f.Fuzz(func(t *testing.T, cpf string) {
		_ = ValidaCPF(cpf)
	})
}
