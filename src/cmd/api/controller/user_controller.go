package controller

import (
	"gdoc-api/src/model"
	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(userService service.UserService) UserController {
	return UserController{
		userService: userService,
	}
}

func (u *UserController) GetAll(c *fiber.Ctx) error {
	items, err := u.userService.GetAll()
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(items)
}

func (u *UserController) GetById(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	user, err := u.userService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(user)
}

func (u *UserController) Post(c *fiber.Ctx) error {
	var user model.User

	if err := parseBody(c, &user); err != nil {
		return sendError(c, err)
	}

	if err := u.userService.Post(&user); err != nil {
		return sendError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

func (u *UserController) Put(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	var user model.User

	if err := parseBody(c, &user); err != nil {
		return sendError(c, err)
	}

	if err := u.userService.Update(id, &user); err != nil {
		return sendError(c, err)
	}

	// relê para devolver o registro como ficou no banco
	updated, err := u.userService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(updated)
}

func (u *UserController) Delete(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	if err := u.userService.Delete(id); err != nil {
		return sendError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
