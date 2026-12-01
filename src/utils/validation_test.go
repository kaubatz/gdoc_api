package utils

import "testing"

func TestValidCNPJ(t *testing.T) {
	tests := []struct {
		cnpj string
		want bool
	}{
		{"11222333000181", true},
		{"12345678000195", true},
		{"12345678000199", false}, // dígito verificador errado
		{"11111111111111", false}, // todos iguais
		{"1122233300018", false},  // 13 dígitos
		{"", false},
	}

	for _, tt := range tests {
		if got := ValidCNPJ(tt.cnpj); got != tt.want {
			t.Errorf("ValidCNPJ(%q) = %v, want %v", tt.cnpj, got, tt.want)
		}
	}
}

func TestOnlyDigits(t *testing.T) {
	if got := OnlyDigits("11.222.333/0001-81"); got != "11222333000181" {
		t.Errorf("OnlyDigits = %q", got)
	}
}

func TestValidUF(t *testing.T) {
	if !ValidUF("SP") || ValidUF("XX") || ValidUF("sp") {
		t.Error("ValidUF retornou valor inesperado")
	}
}
