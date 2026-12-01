package controller

import (
	"gdoc-api/src/model"
	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
)

type CompanyController struct {
	companyService service.CompanyService
}

func NewCompanyController(companyService service.CompanyService) CompanyController {
	return CompanyController{
		companyService: companyService,
	}
}

func (co *CompanyController) GetAll(c *fiber.Ctx) error {
	items, err := co.companyService.GetAll()
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(items)
}

func (co *CompanyController) GetById(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	comp, err := co.companyService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(comp)
}

func (co *CompanyController) Post(c *fiber.Ctx) error {
	var comp model.Company

	if err := parseBody(c, &comp); err != nil {
		return sendError(c, err)
	}

	if err := co.companyService.Post(&comp); err != nil {
		return sendError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(comp)
}

func (co *CompanyController) Put(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	var comp model.Company

	if err := parseBody(c, &comp); err != nil {
		return sendError(c, err)
	}

	if err := co.companyService.Update(id, &comp); err != nil {
		return sendError(c, err)
	}

	// relê para devolver o registro como ficou no banco
	updated, err := co.companyService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(updated)
}

func (co *CompanyController) Delete(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	if err := co.companyService.Delete(id); err != nil {
		return sendError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
