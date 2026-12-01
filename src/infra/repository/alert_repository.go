package repository

import (
	"time"

	"gorm.io/gorm"
)

// documento com prazo (dt_entrega) e os dados que vão no e-mail de alerta
type DueDocument struct {
	IdDocument   int64     `gorm:"column:id"`
	Description  string    `gorm:"column:descricao"`
	DeliveryDate time.Time `gorm:"column:dt_entrega"`
	Recipient    string    `gorm:"column:email"`
	UserName     string    `gorm:"column:nome"`
	Target       string    `gorm:"column:alvo"` // razão social da empresa ou descrição do imóvel
}

// controla os envios em alerta_envio
type AlertRepository struct {
	Db *gorm.DB
}

func NewAlertRepository(db *gorm.DB) AlertRepository {
	return AlertRepository{Db: db}
}

// documentos com dt_entrega entre from e to (inclusive)
func (a *AlertRepository) DueDocuments(from, to time.Time) ([]DueDocument, error) {
	docs := []DueDocument{}
	err := a.Db.Raw(`
		SELECT d.id, d.descricao, d.dt_entrega, u.email, u.nome, COALESCE(e.razao_social, i.descricao) AS alvo
		FROM documento d
		JOIN usuario u ON u.id = d.id_usuario
		LEFT JOIN empresa e ON e.id = d.id_empresa
		LEFT JOIN imovel i ON i.id = d.id_imovel
		WHERE d.dt_entrega BETWEEN ? AND ?
		ORDER BY d.dt_entrega, d.id`, from.Format("2006-01-02"), to.Format("2006-01-02")).
		Scan(&docs).Error

	return docs, err
}

// reserva o envio de um alerta: cria o registro ou reabre um que falhou com menos de maxAttempts
// tentativas. ok = false quando o alerta já foi enviado, está em envio ou esgotou as tentativas
func (a *AlertRepository) Claim(idDocument int64, recipient, alertType string, dueDate time.Time, maxAttempts int) (id int64, ok bool, err error) {
	ids := []int64{}
	err = a.Db.Raw(`
		INSERT INTO alerta_envio (id_documento, destinatario, tipo_alerta, data_vencimento_referencia, status, tentativas)
		VALUES (?, ?, ?, ?, 'PENDENTE', 1)
		ON CONFLICT ON CONSTRAINT ux_alerta_envio DO UPDATE
			SET status = 'PENDENTE', tentativas = alerta_envio.tentativas + 1, erro_resumido = NULL
			WHERE alerta_envio.status = 'FALHA' AND alerta_envio.tentativas < ?
		RETURNING id`, idDocument, recipient, alertType, dueDate.Format("2006-01-02"), maxAttempts).
		Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return 0, false, err
	}

	return ids[0], true, nil
}

// grava o resultado do envio: ENVIADO, ou FALHA com o erro resumido
func (a *AlertRepository) Finish(id int64, sendErr error) error {
	if sendErr == nil {
		return a.Db.Exec(`UPDATE alerta_envio SET status = 'ENVIADO', dt_envio = now() WHERE id = ?`, id).Error
	}

	message := []rune(sendErr.Error())
	if len(message) > 500 {
		message = message[:500]
	}

	return a.Db.Exec(`UPDATE alerta_envio SET status = 'FALHA', erro_resumido = ? WHERE id = ?`, string(message), id).Error
}
