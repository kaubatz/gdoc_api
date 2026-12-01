package controller

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"log"

	"gdoc-api/src/model"
	"gdoc-api/src/service"

	"github.com/gofiber/fiber/v2"
)

type DocumentController struct {
	documentService service.DocumentService
}

func NewDocumentController(documentService service.DocumentService) DocumentController {
	return DocumentController{
		documentService: documentService,
	}
}

func (d *DocumentController) GetAll(c *fiber.Ctx) error {
	items, err := d.documentService.GetAll()
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(items)
}

func (d *DocumentController) GetById(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	doc, err := d.documentService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(doc)
}

// JSON, ou multipart/form-data com os mesmos campos e o PDF opcional no campo "file"
func (d *DocumentController) Post(c *fiber.Ctx) error {
	doc, err := parseDocument(c)
	if err != nil {
		return sendError(c, err)
	}

	if err := d.documentService.Post(&doc); err != nil {
		return sendError(c, err)
	}

	if err := d.uploadIfSent(c, doc.Id); err != nil {
		// arquivo recusado: desfaz o cadastro para o front poder reenviar sem duplicar
		if delErr := d.documentService.Delete(doc.Id); delErr != nil {
			log.Printf("documento %d criado sem arquivo: %v", doc.Id, delErr)
		}
		return sendError(c, err)
	}

	created, err := d.documentService.GetById(doc.Id)
	if err != nil {
		return sendError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(created)
}

func (d *DocumentController) Put(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	doc, err := parseDocument(c)
	if err != nil {
		return sendError(c, err)
	}

	if err := d.documentService.Update(id, &doc); err != nil {
		return sendError(c, err)
	}

	if err := d.uploadIfSent(c, id); err != nil {
		return sendError(c, err)
	}

	// relê para devolver o registro como ficou no banco
	updated, err := d.documentService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(updated)
}

func (d *DocumentController) Delete(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	if err := d.documentService.Delete(id); err != nil {
		return sendError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// multipart com o campo "file" (PDF)
func (d *DocumentController) PostFile(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	if _, err := c.FormFile("file"); err != nil {
		return sendError(c, &service.ValidationError{Message: "Envie o PDF no campo file (multipart/form-data)"})
	}

	if err := d.uploadIfSent(c, id); err != nil {
		return sendError(c, err)
	}

	doc, err := d.documentService.GetById(id)
	if err != nil {
		return sendError(c, err)
	}

	return c.JSON(doc)
}

// PDF inline para visualização; ?download=true força o download
func (d *DocumentController) GetFile(c *fiber.Ctx) error {
	id, err := parseId(c)
	if err != nil {
		return sendError(c, err)
	}

	file, err := d.documentService.OpenFile(id)
	if err != nil {
		return sendError(c, err)
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return sendError(c, err)
	}

	disposition := "inline"
	if c.QueryBool("download") {
		disposition = "attachment"
	}

	c.Set(fiber.HeaderContentType, "application/pdf")
	c.Set(fiber.HeaderContentDisposition, fmt.Sprintf(`%s; filename="documento-%d.pdf"`, disposition, id))
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")

	return c.SendStream(file, int(info.Size())) // o fasthttp fecha o arquivo ao terminar
}

// grava o PDF do campo "file", se a requisição for multipart e trouxer um
func (d *DocumentController) uploadIfSent(c *fiber.Ctx, id int64) error {
	if !isMultipart(c) {
		return nil
	}

	header, err := c.FormFile("file")
	if err != nil {
		return nil
	}

	file, err := header.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	return d.documentService.Upload(id, file)
}

func isMultipart(c *fiber.Ctx) bool {
	return strings.HasPrefix(c.Get(fiber.HeaderContentType), fiber.MIMEMultipartForm)
}

// o BodyParser do Fiber não serve para multipart aqui: vazio viraria 0 / data 0001-01-01 em vez de null
func parseDocument(c *fiber.Ctx) (model.Document, error) {
	var doc model.Document

	if !isMultipart(c) {
		err := parseBody(c, &doc)
		return doc, err
	}

	var err error
	doc.Description = c.FormValue("Description")

	if doc.IdDocumentType, err = formInt64(c, "IdDocumentType"); err != nil {
		return doc, err
	}
	if doc.IdUser, err = formInt64(c, "IdUser"); err != nil {
		return doc, err
	}
	if doc.IdCompany, err = formOptionalInt64(c, "IdCompany"); err != nil {
		return doc, err
	}
	if doc.IdBuilding, err = formOptionalInt64(c, "IdBuilding"); err != nil {
		return doc, err
	}
	if doc.DeliveryDate, err = formOptionalDate(c, "DeliveryDate"); err != nil {
		return doc, err
	}
	doc.RenewalDate, err = formOptionalDate(c, "RenewalDate")

	return doc, err
}

// vazio vira 0 (o service valida obrigatoriedade)
func formInt64(c *fiber.Ctx, name string) (int64, error) {
	n, err := formOptionalInt64(c, name)
	if n == nil {
		return 0, err
	}

	return *n, err
}

// vazio ou "null" vira nil
func formOptionalInt64(c *fiber.Ctx, name string) (*int64, error) {
	value := strings.TrimSpace(c.FormValue(name))
	if value == "" || value == "null" {
		return nil, nil
	}

	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, &service.ValidationError{Message: name + " inválido"}
	}

	return &n, nil
}

// AAAA-MM-DD; vazio ou "null" vira nil
func formOptionalDate(c *fiber.Ctx, name string) (*model.Date, error) {
	value := strings.TrimSpace(c.FormValue(name))
	if value == "" || value == "null" {
		return nil, nil
	}

	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, &service.ValidationError{Message: name + " inválido, use AAAA-MM-DD"}
	}

	return &model.Date{Time: t}, nil
}
