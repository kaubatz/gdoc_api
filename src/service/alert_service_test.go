package service

import (
	"strings"
	"testing"
	"time"

	"gdoc-api/src/infra/repository"
)

func TestAlertTypeFor(t *testing.T) {
	days := []int{30, 7, 1}

	cases := []struct {
		daysLeft int
		want     string
	}{
		{45, ""},
		{30, "D-30"},
		{20, "D-30"},
		{7, "D-7"},
		{5, "D-7"}, // cadastrado perto do prazo: só o marco mais próximo
		{1, "D-1"},
		{0, "D-1"}, // vence hoje
		{-1, "VENCIDO"},
		{-7, "VENCIDO"},
		{-8, ""}, // vencido há muito tempo: sem alerta
	}

	for _, c := range cases {
		if got := alertTypeFor(c.daysLeft, days); got != c.want {
			t.Errorf("alertTypeFor(%d) = %q, quero %q", c.daysLeft, got, c.want)
		}
	}

	if got := alertTypeFor(0, []int{30}); got != "D-30" {
		t.Errorf("lista com um marco: %q", got)
	}
}

func TestAlertEmail(t *testing.T) {
	doc := repository.DueDocument{
		Description:  "Alvará <sede>",
		DeliveryDate: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC),
		UserName:     "Ana Souza",
		Target:       "Empresa Exemplo Ltda",
	}

	subject, text, html := alertEmail(doc, 7)
	if subject != "Prazo em 7 dia(s): Alvará <sede>" {
		t.Errorf("assunto = %q", subject)
	}
	for _, want := range []string{"Olá, Ana.", "10/12/2026", "faltam 7 dia(s)", "Empresa Exemplo Ltda"} {
		if !strings.Contains(text, want) {
			t.Errorf("texto sem %q:\n%s", want, text)
		}
	}
	for _, want := range []string{"Olá, Ana", "Faltam 7 dia(s)", "Urgente", "Alvará &lt;sede&gt;", "Empresa Exemplo Ltda", "10/12/2026"} {
		if !strings.Contains(html, want) {
			t.Errorf("html sem %q", want)
		}
	}
	if strings.Contains(html, "<sede>") {
		t.Error("html não escapou a descrição")
	}

	if subject, _, html := alertEmail(doc, 0); subject != "Prazo vence hoje: Alvará <sede>" || !strings.Contains(html, "Vence hoje") {
		t.Errorf("hoje: %q", subject)
	}

	subject, text, html = alertEmail(doc, -2)
	if subject != "Prazo vencido: Alvará <sede>" || !strings.Contains(text, "há 2 dia(s)") || !strings.Contains(html, "Venceu há 2 dia(s)") || !strings.Contains(html, "Vencido") {
		t.Errorf("vencido: %q\n%s", subject, text)
	}
}

func TestAlertStatusFor(t *testing.T) {
	cases := map[int]string{-1: "Vencido", 0: "Urgente", 7: "Urgente", 8: "Atenção", 15: "Atenção", 16: "Em dia", 30: "Em dia"}
	for days, want := range cases {
		if got := alertStatusFor(days).Badge; got != want {
			t.Errorf("alertStatusFor(%d) = %q, quero %q", days, got, want)
		}
	}
}
