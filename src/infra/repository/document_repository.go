package repository

import (
	"gdoc-api/src/model"

	"gorm.io/gorm"
)

type DocumentRepository struct {
	BaseRepository[model.Document]
}

// construtor
func NewDocumentRepository(db *gorm.DB) DocumentRepository {
	return DocumentRepository{
		BaseRepository: BaseRepository[model.Document]{Db: db},
	}
}

func (d *DocumentRepository) GetByCompany(compId int64) ([]model.Document, error) {
	docs := []model.Document{}
	err := d.Db.Where("id_empresa = ?", compId).Order("id").Find(&docs).Error

	return docs, err
}

// o PUT não mexe no arquivo; ele só muda pelo upload
func (d *DocumentRepository) Update(doc *model.Document) error {
	return d.BaseRepository.Update(doc, "caminho_arquivo")
}

func (d *DocumentRepository) SetFileKey(id int64, key string) error {
	result := d.Db.Model(&model.Document{}).Where("id = ?", id).Update("caminho_arquivo", key)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected < 1 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
