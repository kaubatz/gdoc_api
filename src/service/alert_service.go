package service

import (
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"slices"
	"strings"
	"time"

	"gdoc-api/src/infra/mail"
	"gdoc-api/src/infra/repository"
)

const (
	alertOverdue        = "VENCIDO"
	alertOverdueMaxDays = 7 // prazos vencidos há mais tempo não geram alerta (evita disparo em massa no 1º run)
	alertMaxAttempts    = 3
)

// alertas por e-mail do prazo de entrega (dt_entrega) dos documentos
type AlertService struct {
	alertRepository repository.AlertRepository
	mailer          *mail.HostingerMail
	daysBefore      []int // antecedências em dias, ex.: 30, 7, 1
	location        *time.Location
}

func NewAlertService(alertRepository repository.AlertRepository, mailer *mail.HostingerMail, daysBefore []int, location *time.Location) AlertService {
	return AlertService{
		alertRepository: alertRepository,
		mailer:          mailer,
		daysBefore:      daysBefore,
		location:        location,
	}
}

// envia os alertas devidos em now; erros de um documento são logados e não param os demais
func (a *AlertService) Run(now time.Time) error {
	local := now.In(a.location)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)

	docs, err := a.alertRepository.DueDocuments(today.AddDate(0, 0, -alertOverdueMaxDays), today.AddDate(0, 0, slices.Max(a.daysBefore)))
	if err != nil {
		return err
	}

	for _, doc := range docs {
		daysLeft := int(doc.DeliveryDate.Sub(today).Hours() / 24)

		alertType := alertTypeFor(daysLeft, a.daysBefore)
		if alertType == "" {
			continue
		}

		id, ok, err := a.alertRepository.Claim(doc.IdDocument, doc.Recipient, alertType, doc.DeliveryDate, alertMaxAttempts)
		if err != nil {
			log.Printf("alerta documento %d: %v", doc.IdDocument, err)
			continue
		}
		if !ok {
			continue
		}

		subject, text, html := alertEmail(doc, daysLeft)
		sendErr := a.mailer.Send(doc.Recipient, subject, text, html)
		if sendErr != nil {
			log.Printf("alerta documento %d para %s: %v", doc.IdDocument, doc.Recipient, sendErr)
		}

		if err := a.alertRepository.Finish(id, sendErr); err != nil {
			log.Printf("alerta documento %d: %v", doc.IdDocument, err)
		}
	}

	return nil
}

// alerta para um prazo daqui a daysLeft dias: o menor marco de daysBefore que já foi alcançado
// ("D-7"), "VENCIDO" para prazo passado há até alertOverdueMaxDays dias, ou "" sem alerta
func alertTypeFor(daysLeft int, daysBefore []int) string {
	if daysLeft < 0 {
		if daysLeft >= -alertOverdueMaxDays {
			return alertOverdue
		}
		return ""
	}

	best := -1
	for _, n := range daysBefore {
		if n >= daysLeft && (best == -1 || n < best) {
			best = n
		}
	}

	if best == -1 {
		return ""
	}

	return fmt.Sprintf("D-%d", best)
}

//go:embed alert_email.html
var alertEmailTemplate string

var alertEmailHTML = template.Must(template.New("alert").Parse(alertEmailTemplate))

// situação no e-mail, com as mesmas faixas do dashboard
type alertStatus struct {
	Badge, BadgeColor, BadgeText string
}

func alertStatusFor(daysLeft int) alertStatus {
	switch {
	case daysLeft < 0:
		return alertStatus{"Vencido", "#ef4444", "#ffffff"}
	case daysLeft <= 7:
		return alertStatus{"Urgente", "#f26d6d", "#ffffff"}
	case daysLeft <= 15:
		return alertStatus{"Atenção", "#f59e0b", "#1a1205"}
	default:
		return alertStatus{"Em dia", "#22c55e", "#0b1f12"}
	}
}

// assunto, texto puro e HTML do alerta
func alertEmail(doc repository.DueDocument, daysLeft int) (subject, text, html string) {
	deadline := doc.DeliveryDate.Format("02/01/2006")
	firstName := strings.TrimSpace(doc.UserName)
	if i := strings.IndexByte(firstName, ' '); i > 0 {
		firstName = firstName[:i]
	}

	var status, countdown, intro string
	switch {
	case daysLeft < 0:
		subject = "Prazo vencido: " + doc.Description
		status = fmt.Sprintf("O prazo de entrega venceu em %s (há %d dia(s)).", deadline, -daysLeft)
		countdown = fmt.Sprintf("Venceu há %d dia(s)", -daysLeft)
		intro = "O prazo de entrega de um documento sob sua responsabilidade venceu."
	case daysLeft == 0:
		subject = "Prazo vence hoje: " + doc.Description
		status = fmt.Sprintf("O prazo de entrega vence hoje, %s.", deadline)
		countdown = "Vence hoje"
		intro = "O prazo de entrega de um documento sob sua responsabilidade vence hoje."
	default:
		subject = fmt.Sprintf("Prazo em %d dia(s): %s", daysLeft, doc.Description)
		status = fmt.Sprintf("O prazo de entrega vence em %s (faltam %d dia(s)).", deadline, daysLeft)
		countdown = fmt.Sprintf("Faltam %d dia(s)", daysLeft)
		intro = "O prazo de entrega de um documento sob sua responsabilidade está chegando."
	}

	text = fmt.Sprintf(`Olá, %s.

%s

Documento: %s
Vinculado a: %s
Prazo de entrega: %s

Acesse o GDoc para conferir o documento.

Aviso automático do GDoc.
`, firstName, status, doc.Description, doc.Target, deadline)

	var b strings.Builder
	err := alertEmailHTML.Execute(&b, struct {
		alertStatus
		Subject, FirstName, Intro, Countdown, Deadline, Description, Target string
	}{alertStatusFor(daysLeft), subject, firstName, intro, countdown, deadline, doc.Description, doc.Target})
	if err != nil {
		// template fixo e validado no início; se falhar, o texto puro ainda sai
		log.Printf("template do alerta: %v", err)
		return subject, text, ""
	}

	return subject, text, b.String()
}
