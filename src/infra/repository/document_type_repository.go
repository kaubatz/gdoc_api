package repository

import (
	"gdoc-api/src/model"

	"gorm.io/gorm"
)

type DocumentTypeRepository struct {
	BaseRepository[model.DocumentType]
}

// construtor
func NewDocumentTypeRepository(db *gorm.DB) DocumentTypeRepository {
	return DocumentTypeRepository{
		BaseRepository: BaseRepository[model.DocumentType]{Db: db},
	}
}

func (d *DocumentTypeRepository) GetByType(docType string) ([]model.DocumentType, error) {
	docs := []model.DocumentType{}
	err := d.Db.Where("tipo = ?", docType).Order("id").Find(&docs).Error

	return docs, err
}

// existe outro tipo com a mesma descrição (ignoreId = registro em edição)
func (d *DocumentTypeRepository) Any(description string, ignoreId int64) (bool, error) {
	var count int64

	err := d.Db.Model(&model.DocumentType{}).
		Where("descricao = ? AND id <> ?", description, ignoreId).
		Count(&count).Error

	return count > 0, err
}
