package service

import (
	"strings"
	"time"

	"gdoc-api/src/infra/repository"
	"gdoc-api/src/model"
	"gdoc-api/src/utils"
)

type BuildingService struct {
	buildingRepository repository.BuildingRepository
}

func NewBuildingService(buildingRepository repository.BuildingRepository) BuildingService {
	return BuildingService{
		buildingRepository: buildingRepository,
	}
}

func (b *BuildingService) GetAll() ([]model.Building, error) {
	return b.buildingRepository.GetAll()
}

func (b *BuildingService) GetById(id int64) (model.Building, error) {
	return b.buildingRepository.GetById(id)
}

func (b *BuildingService) Post(bild *model.Building) error {
	bild.Id = 0
	bild.CreatedAt = time.Time{} // definido pelo servidor

	if err := validateBuilding(bild); err != nil {
		return err
	}

	return b.buildingRepository.Post(bild)
}

func (b *BuildingService) Update(id int64, bild *model.Building) error {
	bild.Id = id

	if err := validateBuilding(bild); err != nil {
		return err
	}

	return b.buildingRepository.Update(bild)
}

func (b *BuildingService) Delete(id int64) error {
	return b.buildingRepository.Delete(id)
}

func validateBuilding(bild *model.Building) error {
	bild.State = strings.ToUpper(strings.TrimSpace(bild.State))

	if err := required("Description", bild.Description, "Address", bild.Address, "Number", bild.Number, "Neighborhood", bild.Neighborhood, "City", bild.City, "State", bild.State); err != nil {
		return err
	}

	if !utils.ValidUF(bild.State) {
		return invalid("State inválido")
	}

	if bild.ZipCode != nil {
		zip := utils.OnlyDigits(*bild.ZipCode)
		if len(zip) != 8 {
			return invalid("ZipCode deve ter 8 dígitos")
		}
		bild.ZipCode = &zip
	}

	if bild.IdCompany < 1 {
		return invalid("IdCompany é obrigatório")
	}

	if bild.IdUser < 1 {
		return invalid("IdUser é obrigatório")
	}

	return nil
}
