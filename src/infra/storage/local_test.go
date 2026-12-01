package storage

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestLocalStorage(t *testing.T) {
	s, err := NewLocalStorage(t.TempDir() + "/docs")
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Save("1-abc.pdf", strings.NewReader("%PDF-1.4 teste")); err != nil {
		t.Fatal(err)
	}

	// chave com ../ não sai da pasta
	f, err := s.Open("../../1-abc.pdf")
	if err != nil {
		t.Fatal(err)
	}
	content, _ := io.ReadAll(f)
	f.Close()
	if string(content) != "%PDF-1.4 teste" {
		t.Fatalf("conteúdo = %q", content)
	}

	entries, _ := os.ReadDir(s.dir)
	if len(entries) != 1 {
		t.Fatalf("esperava só o arquivo final, achei %d entradas", len(entries))
	}

	if err := s.Remove("1-abc.pdf"); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove("1-abc.pdf"); err != nil {
		t.Fatalf("remover inexistente deve ser ok: %v", err)
	}
	if _, err := s.Open("1-abc.pdf"); !os.IsNotExist(err) {
		t.Fatalf("esperava não existir, err = %v", err)
	}
}
