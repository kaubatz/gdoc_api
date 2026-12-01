package controller

import (
	"time"

	"gdoc-api/src/model"
	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
)

type loginRequest struct {
	Email    string
	Password string
}

type loginResponse struct {
	Token     string
	ExpiresAt time.Time
	User      model.User
}

type AuthController struct {
	authService service.AuthService
}

func NewAuthController(authService service.AuthService) AuthController {
	return AuthController{
		authService: authService,
	}
}

func (a *AuthController) Login(c *fiber.Ctx) error {
	var req loginRequest

	if err := parseBody(c, &req); err != nil {
		return sendError(c, err)
	}

	user, token, expiresAt, err := a.authService.Login(req.Email, req.Password)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(loginResponse{
		Token:     token,
		ExpiresAt: expiresAt.UTC(),
		User:      user,
	})
}
