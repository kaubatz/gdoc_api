package service

import (
	"strings"
	"time"

	"gdoc-api/src/infra/repository"
	"gdoc-api/src/model"
	"gdoc-api/src/utils"
)

type DocumentTypeService struct {
	documentTypeRepository repository.DocumentTypeRepository
}

func NewDocumentTypeService(documentTypeRepository repository.DocumentTypeRepository) DocumentTypeService {
	return DocumentTypeService{
		documentTypeRepository: documentTypeRepository,
	}
}

func (d *DocumentTypeService) GetAll() ([]model.DocumentType, error) {
	return d.documentTypeRepository.GetAll()
}

func (d *DocumentTypeService) GetById(id int64) (model.DocumentType, error) {
	return d.documentTypeRepository.GetById(id)
}

func (d *DocumentTypeService) Post(dt *model.DocumentType) error {
	dt.Id = 0
	dt.CreatedAt = time.Time{} // definido pelo servidor

	if err := d.validate(dt); err != nil {
		return err
	}

	return d.documentTypeRepository.Post(dt)
}

func (d *DocumentTypeService) Update(id int64, dt *model.DocumentType) error {
	dt.Id = id

	if err := d.validate(dt); err != nil {
		return err
	}

	return d.documentTypeRepository.Update(dt)
}

func (d *DocumentTypeService) Delete(id int64) error {
	return d.documentTypeRepository.Delete(id)
}

func (d *DocumentTypeService) validate(dt *model.DocumentType) error {
	dt.Description = strings.TrimSpace(dt.Description)

	if dt.Description == "" {
		return invalid("Descrição vazia")
	}

	if dt.Type != utils.Company && dt.Type != utils.Building {
		return invalid("Type deve ser " + utils.Company + " ou " + utils.Building)
	}

	if dt.IdUser < 1 {
		return invalid("IdUser é obrigatório")
	}

	exists, err := d.documentTypeRepository.Any(dt.Description, dt.Id)
	if err != nil {
		return err
	}

	if exists {
		return &ConflictError{Message: "Tipo de documento já cadastrado"}
	}

	return nil
}
