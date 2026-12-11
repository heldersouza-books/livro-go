package reflectvalidator

import (
	"fmt"
	"reflect"
	"strings"
)

// erro representa um campo de validacao falhado.
type Erro struct {
	Campo    string
	Mensagem string
}

func (e Erro) Error() string {
	return fmt.Sprintf("%s: %s", e.Campo, e.Mensagem)
}

// Validador inspeciona structs por reflect.
type Validador struct{}

// NovoValidador cria um validador.
func NovoValidador() *Validador {
	return &Validador{}
}

// Validar retorna erros dos campos required vazios.
func (v *Validador) Validar(obj any) []Erro {
	var erros []Erro

	valor := reflect.ValueOf(obj)
	if valor.Kind() == reflect.Ptr {
		if valor.IsNil() {
			return []Erro{{
				Campo:    "<raiz>",
				Mensagem: "ponteiro nulo",
			}}
		}
		valor = valor.Elem()
	}

	if valor.Kind() != reflect.Struct {
		return []Erro{{
			Campo:    "<raiz>",
			Mensagem: "tipo nao e struct",
		}}
	}

	tipo := valor.Type()
	for i := 0; i < tipo.NumField(); i++ {
		campo := tipo.Field(i)

		// Campos nao exportados sao ignorados.
		if campo.PkgPath != "" {
			continue
		}
		tag := campo.Tag.Get("validate")

		if tag == "" {
			continue
		}

		partes := strings.Split(tag, ",")
		obrigatorio := false
		for _, p := range partes {
			if p == "required" {
				obrigatorio = true
			}
		}
		if !obrigatorio {
			continue
		}

		campoValor := valor.Field(i)
		if !campoValor.IsValid() {
			erros = append(erros, Erro{
				Campo:    campo.Name,
				Mensagem: "campo invalido",
			})
			continue
		}

		if estaVazio(campoValor) {
			erros = append(erros, Erro{
				Campo:    campo.Name,
				Mensagem: "e obrigatorio",
			})
		}
	}

	return erros
}

func estaVazio(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return v.String() == ""
	case reflect.Int, reflect.Int8, reflect.Int16,
		reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16,
		reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Slice, reflect.Map:
		return v.Len() == 0
	case reflect.Interface, reflect.Ptr:
		return v.IsNil()
	}
	return false
}
