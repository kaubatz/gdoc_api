package model

import (
	"time"
)

type Building struct {
	Id           int64     `gorm:"column:id;primaryKey"`
	Description  string    `gorm:"column:descricao"`
	Address      string    `gorm:"column:endereco"`
	Number       string    `gorm:"column:numero"`
	Complement   *string   `gorm:"column:complemento"`
	Neighborhood string    `gorm:"column:bairro"`
	City         string    `gorm:"column:cidade"`
	State        string    `gorm:"column:uf"`
	ZipCode      *string   `gorm:"column:cep"`
	IdUser       int64     `gorm:"column:id_usuario"`
	CreatedAt    time.Time `gorm:"column:dt_cadastro;autoCreateTime"`
	IdCompany    int64     `gorm:"column:id_empresa"`
	Company      Company   `gorm:"foreignKey:IdCompany" json:"-"`
	User         User      `gorm:"foreignKey:IdUser" json:"-"`
}

func (Building) TableName() string { return "imovel" }
