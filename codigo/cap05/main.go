package main

import (
	"errors"
	"fmt"
	"strings"
)

// DocType define o tipo do documento validado.
type DocType string

const (
	TypeCPF     DocType = "CPF"
	TypeCNPJ    DocType = "CNPJ"
	TypeUnknown DocType = "DESCONHECIDO"
)

// ValidationResult: resultado detalhado da validação.
type ValidationResult struct {
	Original  string
	Sanitized string
	Type      DocType
	Valid     bool
	Message   string
}

// Sanitizer é uma função de primeira classe
// usada para limpar strings.
type Sanitizer func(string) string

// cleanDigits remove caracteres não numéricos;
// é uma função anônima atribuída a uma variável.
var cleanDigits Sanitizer = func(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// FormatCPF formata um CPF limpo:
// padrão 000.000.000-00.
func FormatCPF(cpf string) (string, error) {
	s := cleanDigits(cpf)
	if len(s) != 11 {
		return "", errors.New(
			"CPF deve conter exatamente 11 dígitos")
	}
	return fmt.Sprintf("%s.%s.%s-%s",
		s[0:3], s[3:6], s[6:9], s[9:11]), nil
}

// FormatCNPJ formata um CNPJ limpo:
// padrão 00.000.000/0000-00.
func FormatCNPJ(cnpj string) (string, error) {
	s := cleanDigits(cnpj)
	if len(s) != 14 {
		return "", errors.New(
			"CNPJ deve conter exatamente 14 dígitos")
	}
	return fmt.Sprintf("%s.%s.%s/%s-%s",
		s[0:2], s[2:5], s[5:8], s[8:12], s[12:14]), nil
}

// ValidateCPF valida os dígitos verificadores do CPF.
// Dígito errado não é erro: devolve false, nil;
// erro só se a entrada for malformada.
func ValidateCPF(cpf string) (bool, error) {
	s := cleanDigits(cpf)
	if len(s) != 11 {
		return false, fmt.Errorf(
			"tamanho inválido para CPF: %d dígitos", len(s))
	}

	// Rejeita sequências repetidas (ex: 111.111.111-11)
	allEqual := true
	for i := 1; i < 11; i++ {
		if s[i] != s[0] {
			allEqual = false
			break
		}
	}
	if allEqual {
		return false, errors.New(
			"CPF com dígitos repetidos é inválido")
	}

	// Cálculo do 1º dígito verificador
	sum := 0
	weight := 10
	for i := 0; i < 9; i++ {
		digit := int(s[i] - '0')
		sum += digit * weight
		weight--
	}
	rem := (sum * 10) % 11
	if rem == 10 {
		rem = 0
	}
	if rem != int(s[9]-'0') {
		return false, nil
	}

	// Cálculo do 2º dígito verificador
	sum = 0
	weight = 11
	for i := 0; i < 10; i++ {
		digit := int(s[i] - '0')
		sum += digit * weight
		weight--
	}
	rem = (sum * 10) % 11
	if rem == 10 {
		rem = 0
	}
	if rem != int(s[10]-'0') {
		return false, nil
	}

	return true, nil
}

// ValidateCNPJ valida os dígitos verificadores do CNPJ.
// Dígito errado não é erro: devolve false, nil;
// erro só se a entrada for malformada.
func ValidateCNPJ(cnpj string) (bool, error) {
	s := cleanDigits(cnpj)
	if len(s) != 14 {
		return false, fmt.Errorf(
			"tamanho inválido para CNPJ: %d dígitos", len(s))
	}

	// Rejeita sequências repetidas
	allEqual := true
	for i := 1; i < 14; i++ {
		if s[i] != s[0] {
			allEqual = false
			break
		}
	}
	if allEqual {
		return false, errors.New(
			"CNPJ com dígitos repetidos é inválido")
	}

	// Pesos para o 1º dígito
	weights1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += int(s[i]-'0') * weights1[i]
	}
	rem := sum % 11
	digit1 := 0
	if rem >= 2 {
		digit1 = 11 - rem
	}
	if digit1 != int(s[12]-'0') {
		return false, nil
	}

	// Pesos para o 2º dígito
	weights2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum = 0
	for i := 0; i < 13; i++ {
		sum += int(s[i]-'0') * weights2[i]
	}
	rem = sum % 11
	digit2 := 0
	if rem >= 2 {
		digit2 = 11 - rem
	}
	if digit2 != int(s[13]-'0') {
		return false, nil
	}

	return true, nil
}

// ValidateDocument identifica se é CPF ou CNPJ e valida.
func ValidateDocument(doc string) ValidationResult {
	s := cleanDigits(doc)
	res := ValidationResult{
		Original:  doc,
		Sanitized: s,
		Type:      TypeUnknown,
		Valid:     false,
	}

	switch len(s) {
	case 11:
		res.Type = TypeCPF
		valid, err := ValidateCPF(s)
		res.Valid = valid
		if err != nil {
			res.Message = err.Error()
		} else if !valid {
			res.Message = "Dígitos verificadores inválidos"
		} else {
			res.Message = "CPF válido"
			if formatted, err := FormatCPF(s); err == nil {
				res.Sanitized = formatted
			}
		}
	case 14:
		res.Type = TypeCNPJ
		valid, err := ValidateCNPJ(s)
		res.Valid = valid
		if err != nil {
			res.Message = err.Error()
		} else if !valid {
			res.Message = "Dígitos verificadores inválidos"
		} else {
			res.Message = "CNPJ válido"
			if formatted, err := FormatCNPJ(s); err == nil {
				res.Sanitized = formatted
			}
		}
	default:
		res.Message = fmt.Sprintf(
			"Comprimento inválido (%d dígitos)", len(s))
	}

	return res
}

// ValidateBatch processa múltiplos documentos
// de forma variádica.
func ValidateBatch(docs ...string) []ValidationResult {
	results := make([]ValidationResult, len(docs))
	for i, doc := range docs {
		results[i] = ValidateDocument(doc)
	}
	return results
}

func main() {
	fmt.Println("=== Biblioteca de Validação de CPF/CNPJ " +
		"(DocValidator) ===")
	fmt.Println()

	// Amostras de teste (válidos e inválidos)
	testDocs := []string{
		"123.456.789-09",     // CPF válido (exemplo didático)
		"529.982.247-25",     // CPF válido conhecido
		"111.111.111-11",     // Inválido (repetido)
		"00.000.000/0001-91", // CNPJ válido (Banco do Brasil)
		"11.222.333/0001-81", // CNPJ válido
		"12.345.678/0001-95", // CNPJ válido
		"12345",              // Tamanho inválido
	}

	// Usando função variádica
	results := ValidateBatch(testDocs...)

	for idx, r := range results {
		status := "❌ INVÁLIDO"
		if r.Valid {
			status = "✅ VÁLIDO"
		}
		fmt.Printf("[%d] Documento: %-20s | Tipo: %-6s | "+
			"Status: %s | Motivo: %s\n",
			idx+1, r.Original, r.Type, status, r.Message)
		if r.Valid {
			fmt.Printf("    Formatado: %s\n", r.Sanitized)
		}
	}

	fmt.Println()
	fmt.Println("Validação em lote concluída com sucesso.")
}
