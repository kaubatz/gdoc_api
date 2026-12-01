package repository

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// operações de CRUD comuns a todas as entidades
type BaseRepository[T any] struct {
	Db *gorm.DB
}

func (r *BaseRepository[T]) Post(m *T) error {
	return r.Db.Omit(clause.Associations).Create(m).Error
}

func (r *BaseRepository[T]) GetAll() ([]T, error) {
	items := []T{}
	err := r.Db.Order("id").Find(&items).Error

	return items, err
}

func (r *BaseRepository[T]) GetById(id int64) (T, error) {
	var m T
	err := r.Db.First(&m, id).Error

	return m, err
}

// atualiza todos os campos (inclusive vazios), exceto id, dt_cadastro e os informados em omit
func (r *BaseRepository[T]) Update(m *T, omit ...string) error {
	omit = append(omit, "id", "dt_cadastro", clause.Associations)

	result := r.Db.Model(m).Select("*").Omit(omit...).Updates(m)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected < 1 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (r *BaseRepository[T]) Delete(id int64) error {
	result := r.Db.Delete(new(T), id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected < 1 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
