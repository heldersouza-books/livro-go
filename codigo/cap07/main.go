package main

import (
	"fmt"
	"strings"
	"unicode"
)

var acentos = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ç", "c",
)

// GerarSlug converte um título em um slug em minúsculas.
func GerarSlug(titulo string) string {
	texto := acentos.Replace(strings.ToLower(titulo))
	var slug strings.Builder
	separadorPendente := false

	for _, caractere := range texto {
		if unicode.IsLetter(caractere) ||
			unicode.IsDigit(caractere) {
			if separadorPendente && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			slug.WriteRune(caractere)
			separadorPendente = false
		} else {
			separadorPendente = true
		}
	}

	return slug.String()
}

func main() {
	titulos := []string{
		"Go na Prática: do Primeiro Programa à Produção",
		"Strings, runes e texto!",
		"  Espaços   e pontuação... ",
	}

	for _, titulo := range titulos {
		fmt.Printf("%-48s -> %s\n", titulo, GerarSlug(titulo))
	}
}
