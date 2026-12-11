package pedidos

import "strings"

func ValidaCPF(cpf string) bool {
	cpf = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, cpf)
	if len(cpf) != 11 {
		return false
	}
	primeiro := rune(cpf[0])
	for _, r := range cpf {
		if r != primeiro {
			return true
		}
	}
	return false
}

func CalculaFrete(peso, distancia float64) float64 {
	if peso < 0 || distancia < 0 {
		return 0
	}
	return peso*0.5 + distancia*0.1
}

func AplicaDesconto(valor, percentual float64) float64 {
	if percentual < 0 || percentual > 100 {
		return valor
	}
	return valor * (1 - percentual/100)
}
