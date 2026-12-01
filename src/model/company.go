package model

import (
	"time"
)

type Company struct {
	Id           int64     `gorm:"column:id;primaryKey"`
	CNPJ         string    `gorm:"column:cnpj"`
	LegalName    string    `gorm:"column:razao_social"`
	Address      string    `gorm:"column:endereco"`
	Number       *string   `gorm:"column:numero"`
	Complement   *string   `gorm:"column:complemento"`
	Neighborhood *string   `gorm:"column:bairro"`
	City         string    `gorm:"column:cidade"`
	State        string    `gorm:"column:uf"`
	PhoneNumber  *string   `gorm:"column:telefone"`
	IdUser       int64     `gorm:"column:id_usuario"`
	CreatedAt    time.Time `gorm:"column:dt_cadastro;autoCreateTime"`
	User         User      `gorm:"foreignKey:IdUser" json:"-"`
}

func (Company) TableName() string { return "empresa" }
