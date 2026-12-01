package model

import (
	"time"
)

type User struct {
	Id           int64     `gorm:"column:id;primaryKey"`
	Name         string    `gorm:"column:nome"`
	PhoneNumber  *string   `gorm:"column:celular"`
	Email        string    `gorm:"column:email"`
	PasswordHash string    `gorm:"column:senha_hash" json:"-"`
	Password     string    `gorm:"-" json:",omitempty"` // somente entrada; gravado como hash
	AccessLevel  string    `gorm:"column:nivel"`
	CreatedAt    time.Time `gorm:"column:dt_cadastro;autoCreateTime"`
}

func (User) TableName() string { return "usuario" }

// type Permission struct {
// 	Id          int
// 	Description string
// }

// type UserPermission struct {
// 	Id           int
// 	IdUser       int
// 	IdPermission int
// 	User         User `gorm:"foreignKey:IdUser"`
// 	Permission   Permission
// }
