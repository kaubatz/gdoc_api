package model

import (
	"encoding/json"
	"time"
)

// exatamente um entre IdCompany e IdBuilding deve ser informado
type Document struct {
	Id             int64        `gorm:"column:id;primaryKey"`
	Description    string       `gorm:"column:descricao"`
	IdBuilding     *int64       `gorm:"column:id_imovel"`
	IdCompany      *int64       `gorm:"column:id_empresa"`
	IdDocumentType int64        `gorm:"column:id_tipo_documento"`
	DeliveryDate   *Date        `gorm:"column:dt_entrega"`
	RenewalDate    *Date        `gorm:"column:dt_renovacao"`
	IdUser         int64        `gorm:"column:id_usuario"`
	CreatedAt      time.Time    `gorm:"column:dt_cadastro;autoCreateTime"`
	FileKey        *string      `gorm:"column:caminho_arquivo" json:"-"` // chave interna, não vai para o cliente
	Company        *Company     `gorm:"foreignKey:IdCompany" json:"-"`
	Building       *Building    `gorm:"foreignKey:IdBuilding" json:"-"`
	DocumentType   DocumentType `gorm:"foreignKey:IdDocumentType" json:"-"`
}

func (Document) TableName() string { return "documento" }

// acrescenta HasFile na resposta sem expor a chave do arquivo
func (d Document) MarshalJSON() ([]byte, error) {
	type plain Document // sem o método, evita recursão

	return json.Marshal(struct {
		plain
		HasFile bool
	}{plain(d), d.FileKey != nil})
}
