package controller

import (
	"gdoc-api/src/model"
	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
)

type BuildingController struct {
	buildingService service.BuildingService
}

func NewBuildingController(buildingService service.BuildingService) BuildingController {
	return BuildingController{
		buildingService: buildingService,
	}
}

func (b *BuildingController) GetAll(c *fiber.Ctx) error {
	items, err := b.buildingService.GetAll()
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(items)
}

func (b *BuildingController) GetById(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	bild, err := b.buildingService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(bild)
}

func (b *BuildingController) Post(c *fiber.Ctx) error {
	var bild model.Building

	if err := parseBody(c, &bild); err != nil {
		return sendError(c, err)
	}

	if err := b.buildingService.Post(&bild); err != nil {
		return sendError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(bild)
}

func (b *BuildingController) Put(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	var bild model.Building

	if err := parseBody(c, &bild); err != nil {
		return sendError(c, err)
	}

	if err := b.buildingService.Update(id, &bild); err != nil {
		return sendError(c, err)
	}

	// relê para devolver o registro como ficou no banco
	updated, err := b.buildingService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(updated)
}

func (b *BuildingController) Delete(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	if err := b.buildingService.Delete(id); err != nil {
		return sendError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
