package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"text/template"
)

var tmpl = template.Must(template.New("stringer").Parse(
	`package {{ .Pacote }}
{{ range .Structs }}
func (s {{ .Nome }}) String() string {
	return "{{ .Nome }}{}"
}
{{ end }}`))

type dados struct {
	Pacote  string
	Structs []struct {
		Nome string
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: gerador <caminho-pacote>")
		os.Exit(1)
	}
	caminho := os.Args[1]

	fset := token.NewFileSet()
	arquivos, err := parser.ParseDir(fset, caminho, nil, 0)
	if err != nil {
		fmt.Println("erro ao parsear:", err)
		os.Exit(1)
	}

	var resultado dados
	for nomePacote, arq := range arquivos {
		resultado.Pacote = nomePacote
		ast.Inspect(arq, func(n ast.Node) bool {
			gen, ok := n.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				return true
			}
			for _, espec := range gen.Specs {
				ts, ok := espec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, ok := ts.Type.(*ast.StructType); ok {
					resultado.Structs = append(resultado.Structs,
						struct{ Nome string }{Nome: ts.Name.Name})
				}
			}
			return true
		})
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, resultado); err != nil {
		fmt.Println("erro ao gerar:", err)
		os.Exit(1)
	}

	// Formata o codigo gerado antes de gravar.
	formatado, err := format.Source(buf.Bytes())
	if err != nil {
		fmt.Println("erro ao formatar:", err)
		os.Exit(1)
	}
	saida := caminho + "/stringer_generated.go"
	err = os.WriteFile(saida, formatado, 0644)
	if err != nil {
		fmt.Println("erro ao criar saida:", err)
		os.Exit(1)
	}

	fmt.Println("codigo gerado em", caminho)
}
