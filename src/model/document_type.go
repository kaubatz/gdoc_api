package model

import (
	"time"
)

type DocumentType struct {
	Id          int64     `gorm:"column:id;primaryKey"`
	Description string    `gorm:"column:descricao"`
	Type        string    `gorm:"column:tipo"`
	IdUser      int64     `gorm:"column:id_usuario"`
	CreatedAt   time.Time `gorm:"column:dt_cadastro;autoCreateTime"`
	User        User      `gorm:"foreignKey:IdUser" json:"-"`
}

func (DocumentType) TableName() string { return "tipo_documento" }
