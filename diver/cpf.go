package diver

import (
	"strings"
)

func cleanCPF(raw string) string {
	replacer := strings.NewReplacer("-", "", ".", "", " ", "")
	return replacer.Replace(raw)
}

// verifyCheckDigit applies CPF check digit rules to determine its validity.
func verifyCheckDigit(cpf string, count int) bool {
	sum := 0
	for i, weight := 0, count+1; i < count; i, weight = i+1, weight-1 {
		sum += int(cpf[i]-'0') * weight
	}

	remainder := (sum * 10) % 11
	digit := remainder
	if remainder == 10 {
		digit = 0
	}

	if digit != int(cpf[count]-'0') {
		return false
	}

	return true
}

// IsCPFValid reports whether raw is a valid Brazilian CPF.
func IsCPFValid(raw string) bool {
	cpf := cleanCPF(raw)

	if len(cpf) != 11 {
		return false
	}

	allEqual := true
	for i := 0; i < len(cpf); i++ {
		if cpf[i] != cpf[0] {
			allEqual = false
		}
		if cpf[i] < '0' || cpf[i] > '9' {
			return false
		}
	}
	if allEqual {
		return false
	}

	return verifyCheckDigit(cpf, 9) && verifyCheckDigit(cpf, 10)
}
