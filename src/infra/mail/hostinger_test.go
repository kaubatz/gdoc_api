package mail

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHostingerMailSend(t *testing.T) {
	var got map[string]any
	var auth, path string
	status := http.StatusOK

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, path = r.Header.Get("Authorization"), r.URL.Path
		json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		w.Write([]byte(`{"error":"Forbidden."}`))
	}))
	defer server.Close()

	h := NewHostingerMail("tok", "42", "gdoc")
	if !strings.HasSuffix(h.sendURL, "/api/v1/mailboxes/42/send") {
		t.Fatalf("url = %s", h.sendURL)
	}
	h.sendURL = server.URL + "/api/v1/mailboxes/42/send"

	if err := h.Send("ana@exemplo.com", "Assunto", "Corpo", "<p>Corpo</p>"); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer tok" || path != "/api/v1/mailboxes/42/send" {
		t.Errorf("auth = %q, path = %q", auth, path)
	}
	if to, _ := got["to"].([]any); len(to) != 1 || to[0] != "ana@exemplo.com" || got["subject"] != "Assunto" || got["text"] != "Corpo" || got["displayName"] != "gdoc" {
		t.Errorf("corpo = %v", got)
	}

	if got["html"] != "<p>Corpo</p>" {
		t.Errorf("html = %v", got["html"])
	}

	got = nil
	status = http.StatusForbidden
	if err := h.Send("ana@exemplo.com", "x", "y", ""); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("esperava erro 403, veio %v", err)
	}
	if _, ok := got["html"]; ok {
		t.Errorf("html vazio não deveria ir no corpo")
	}
}
