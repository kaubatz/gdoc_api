package utils

import (
	"strings"
	"unicode"
)

var ufs = map[string]bool{
	"AC": true, "AL": true, "AP": true, "AM": true, "BA": true, "CE": true, "DF": true,
	"ES": true, "GO": true, "MA": true, "MT": true, "MS": true, "MG": true, "PA": true,
	"PB": true, "PR": true, "PE": true, "PI": true, "RJ": true, "RN": true, "RS": true,
	"RO": true, "RR": true, "SC": true, "SP": true, "SE": true, "TO": true,
}

// remove tudo que não for dígito (ex.: máscara de CNPJ/CEP)
func OnlyDigits(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

func ValidUF(uf string) bool {
	return ufs[uf]
}

// valida tamanho e dígitos verificadores de um CNPJ só com dígitos
func ValidCNPJ(cnpj string) bool {
	if len(cnpj) != 14 || strings.Count(cnpj, cnpj[:1]) == 14 {
		return false
	}

	digit := func(n int) byte {
		weight, sum := n-7, 0
		for i := 0; i < n; i++ {
			sum += int(cnpj[i]-'0') * weight
			weight--
			if weight < 2 {
				weight = 9
			}
		}
		rest := sum % 11
		if rest < 2 {
			return '0'
		}
		return byte('0' + 11 - rest)
	}

	return cnpj[12] == digit(12) && cnpj[13] == digit(13)
}
