package repository

import (
	"gdoc-api/src/model"

	"gorm.io/gorm"
)

type CompanyRepository struct {
	BaseRepository[model.Company]
}

// construtor
func NewCompanyRepository(db *gorm.DB) CompanyRepository {
	return CompanyRepository{
		BaseRepository: BaseRepository[model.Company]{Db: db},
	}
}
