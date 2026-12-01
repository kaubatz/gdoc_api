package api

import (
	"slices"
	"testing"
)

func TestParseDaysBefore(t *testing.T) {
	if got, err := parseDaysBefore(""); err != nil || !slices.Equal(got, []int{30, 7, 1}) {
		t.Errorf("padrão = %v, %v", got, err)
	}

	if got, err := parseDaysBefore(" 15, 3 "); err != nil || !slices.Equal(got, []int{15, 3}) {
		t.Errorf("lista = %v, %v", got, err)
	}

	for _, bad := range []string{"30,,7", "a", "-1"} {
		if _, err := parseDaysBefore(bad); err == nil {
			t.Errorf("%q deveria ser inválido", bad)
		}
	}
}
