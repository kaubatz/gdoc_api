package controller

import (
	"gdoc-api/src/model"
	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
)

type DocumentTypeController struct {
	documentTypeService service.DocumentTypeService
}

func NewDocumentTypeController(documentTypeService service.DocumentTypeService) DocumentTypeController {
	return DocumentTypeController{
		documentTypeService: documentTypeService,
	}
}

func (d *DocumentTypeController) GetAll(c *fiber.Ctx) error {
	items, err := d.documentTypeService.GetAll()
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(items)
}

func (d *DocumentTypeController) GetById(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	documentType, err := d.documentTypeService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(documentType)
}

func (d *DocumentTypeController) Post(c *fiber.Ctx) error {
	var documentType model.DocumentType

	if err := parseBody(c, &documentType); err != nil {
		return sendError(c, err)
	}

	if err := d.documentTypeService.Post(&documentType); err != nil {
		return sendError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(documentType)
}

func (d *DocumentTypeController) Put(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	var documentType model.DocumentType

	if err := parseBody(c, &documentType); err != nil {
		return sendError(c, err)
	}

	if err := d.documentTypeService.Update(id, &documentType); err != nil {
		return sendError(c, err)
	}

	// relê para devolver o registro como ficou no banco
	updated, err := d.documentTypeService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(updated)
}

func (d *DocumentTypeController) Delete(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	if err := d.documentTypeService.Delete(id); err != nil {
		return sendError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
