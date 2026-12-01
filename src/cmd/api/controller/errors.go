package controller

import (
	"errors"
	"log"
	"strconv"

	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// mensagens para violações de constraint específicas
var constraintMessages = map[string]string{
	"ux_usuario_email": "Email já cadastrado",
}

func parseId(c *fiber.Ctx) (int64, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, &service.ValidationError{Message: "id inválido"}
	}

	return id, nil
}

func parseBody(c *fiber.Ctx, out any) error {
	if err := c.BodyParser(out); err != nil {
		return &service.ValidationError{Message: "Corpo inválido: " + err.Error()}
	}

	return nil
}

// converte o erro em status HTTP + mensagem (string JSON)
func sendError(c *fiber.Ctx, err error) error {
	status, message := fiber.StatusInternalServerError, "Erro interno"

	var validationErr *service.ValidationError
	var conflictErr *service.ConflictError
	var unauthorizedErr *service.UnauthorizedError
	var notFoundErr *service.NotFoundError
	var pgErr *pgconn.PgError

	switch {
	case errors.As(err, &validationErr):
		status, message = fiber.StatusBadRequest, validationErr.Message
	case errors.As(err, &conflictErr):
		status, message = fiber.StatusConflict, conflictErr.Message
	case errors.As(err, &unauthorizedErr):
		status, message = fiber.StatusUnauthorized, unauthorizedErr.Message
	case errors.As(err, &notFoundErr):
		status, message = fiber.StatusNotFound, notFoundErr.Message
	case errors.Is(err, gorm.ErrRecordNotFound):
		status, message = fiber.StatusNotFound, "Registro não encontrado"
	case errors.As(err, &pgErr):
		switch pgErr.Code {
		case "23505": // unique
			status, message = fiber.StatusConflict, "Registro já cadastrado"
		case "23503": // foreign key
			if c.Method() == fiber.MethodDelete {
				status, message = fiber.StatusConflict, "Registro possui vínculos e não pode ser excluído"
			} else {
				status, message = fiber.StatusUnprocessableEntity, "Registro relacionado não encontrado"
			}
		case "23514", "22001": // check, tamanho
			status, message = fiber.StatusBadRequest, "Valor inválido"
		}

		if m, ok := constraintMessages[pgErr.ConstraintName]; ok {
			message = m
		}
	}

	if status == fiber.StatusInternalServerError {
		log.Println(err)
	}

	return c.Status(status).JSON(message)
}
