package repository

import (
	"gdoc-api/src/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	BaseRepository[model.User]
}

// construtor
func NewUserRepository(db *gorm.DB) UserRepository {
	return UserRepository{
		BaseRepository: BaseRepository[model.User]{Db: db},
	}
}

func (u *UserRepository) GetByEmail(email string) (model.User, error) {
	var user model.User
	err := u.Db.Where("lower(email) = lower(?)", email).First(&user).Error

	return user, err
}
