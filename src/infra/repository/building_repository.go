package repository

import (
	"gdoc-api/src/model"

	"gorm.io/gorm"
)

type BuildingRepository struct {
	BaseRepository[model.Building]
}

// construtor
func NewBuildingRepository(db *gorm.DB) BuildingRepository {
	return BuildingRepository{
		BaseRepository: BaseRepository[model.Building]{Db: db},
	}
}
