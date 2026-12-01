package service

import "strings"

// dado de entrada inválido (HTTP 400)
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// conflito com registro existente (HTTP 409)
type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string { return e.Message }

// credenciais ou token inválidos (HTTP 401)
type UnauthorizedError struct {
	Message string
}

func (e *UnauthorizedError) Error() string { return e.Message }

// recurso inexistente com mensagem própria (HTTP 404)
type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string { return e.Message }

func invalid(message string) error {
	return &ValidationError{Message: message}
}

// pares nome, valor: required("Name", user.Name, "Email", user.Email)
func required(fields ...string) error {
	for i := 0; i+1 < len(fields); i += 2 {
		if strings.TrimSpace(fields[i+1]) == "" {
			return invalid(fields[i] + " é obrigatório")
		}
	}

	return nil
}
