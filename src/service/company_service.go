package service

import (
	"strings"
	"time"

	"gdoc-api/src/infra/repository"
	"gdoc-api/src/model"
	"gdoc-api/src/utils"
)

type CompanyService struct {
	companyRepository repository.CompanyRepository
}

func NewCompanyService(companyRepository repository.CompanyRepository) CompanyService {
	return CompanyService{
		companyRepository: companyRepository,
	}
}

func (c *CompanyService) GetAll() ([]model.Company, error) {
	return c.companyRepository.GetAll()
}

func (c *CompanyService) GetById(id int64) (model.Company, error) {
	return c.companyRepository.GetById(id)
}

func (c *CompanyService) Post(comp *model.Company) error {
	comp.Id = 0
	comp.CreatedAt = time.Time{} // definido pelo servidor

	if err := validateCompany(comp); err != nil {
		return err
	}

	return c.companyRepository.Post(comp)
}

func (c *CompanyService) Update(id int64, comp *model.Company) error {
	comp.Id = id

	if err := validateCompany(comp); err != nil {
		return err
	}

	return c.companyRepository.Update(comp)
}

func (c *CompanyService) Delete(id int64) error {
	return c.companyRepository.Delete(id)
}

func validateCompany(comp *model.Company) error {
	comp.CNPJ = utils.OnlyDigits(comp.CNPJ)
	comp.State = strings.ToUpper(strings.TrimSpace(comp.State))

	if err := required("CNPJ", comp.CNPJ, "LegalName", comp.LegalName, "Address", comp.Address, "City", comp.City, "State", comp.State); err != nil {
		return err
	}

	if !utils.ValidCNPJ(comp.CNPJ) {
		return invalid("CNPJ inválido")
	}

	if !utils.ValidUF(comp.State) {
		return invalid("State inválido")
	}

	if comp.IdUser < 1 {
		return invalid("IdUser é obrigatório")
	}

	return nil
}
