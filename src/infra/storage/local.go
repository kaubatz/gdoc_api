package storage

import (
	"io"
	"os"
	"path/filepath"
)

// arquivos em uma pasta local (volume no container); a chave é gerada pela API, nunca vem do cliente
type LocalStorage struct {
	dir string
}

func NewLocalStorage(dir string) (LocalStorage, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return LocalStorage{}, err
	}

	return LocalStorage{dir: dir}, nil
}

// grava em um temporário e renomeia, para nunca deixar um arquivo pela metade com o nome final
func (s *LocalStorage) Save(key string, content io.Reader) error {
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // sem efeito depois do rename

	if _, err := io.Copy(tmp, content); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), s.path(key))
}

func (s *LocalStorage) Open(key string) (*os.File, error) {
	return os.Open(s.path(key))
}

func (s *LocalStorage) Remove(key string) error {
	err := os.Remove(s.path(key))
	if os.IsNotExist(err) {
		return nil
	}

	return err
}

// Base impede que a chave saia da pasta
func (s *LocalStorage) path(key string) string {
	return filepath.Join(s.dir, filepath.Base(key))
}
