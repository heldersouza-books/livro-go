package main

import "testing"

func TestGerarSlug(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "acentos em português",
			input: "Go na Prática: produção",
			want:  "go-na-pratica-producao",
		},
		{
			name:  "separadores repetidos",
			input: "  Olá...   mundo! ",
			want:  "ola-mundo",
		},
		{
			name:  "outras letras unicode",
			input: "東京",
			want:  "東京",
		},
		{
			name:  "sem letras ou números",
			input: "--- !!!",
			want:  "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := GerarSlug(test.input); got != test.want {
				t.Errorf("GerarSlug(%q) = %q; want %q",
					test.input, got, test.want)
			}
		})
	}
}
