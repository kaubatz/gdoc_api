package service

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"gdoc-api/src/infra/repository"
	"gdoc-api/src/infra/storage"
	"gdoc-api/src/model"
	"gdoc-api/src/utils"

	"gorm.io/gorm"
)

type DocumentService struct {
	documentRepository     repository.DocumentRepository
	documentTypeRepository repository.DocumentTypeRepository
	fileStorage            storage.LocalStorage
}

func NewDocumentService(documentRepository repository.DocumentRepository, documentTypeRepository repository.DocumentTypeRepository, fileStorage storage.LocalStorage) DocumentService {
	return DocumentService{
		documentRepository:     documentRepository,
		documentTypeRepository: documentTypeRepository,
		fileStorage:            fileStorage,
	}
}

func (d *DocumentService) GetAll() ([]model.Document, error) {
	return d.documentRepository.GetAll()
}

func (d *DocumentService) GetById(id int64) (model.Document, error) {
	return d.documentRepository.GetById(id)
}

func (d *DocumentService) Post(doc *model.Document) error {
	doc.Id = 0
	doc.CreatedAt = time.Time{} // definido pelo servidor

	if err := d.validate(doc); err != nil {
		return err
	}

	return d.documentRepository.Post(doc)
}

func (d *DocumentService) Update(id int64, doc *model.Document) error {
	doc.Id = id

	if err := d.validate(doc); err != nil {
		return err
	}

	return d.documentRepository.Update(doc)
}

func (d *DocumentService) Delete(id int64) error {
	doc, err := d.documentRepository.GetById(id)
	if err != nil {
		return err
	}

	if err := d.documentRepository.Delete(id); err != nil {
		return err
	}

	d.removeFile(doc.FileKey)
	return nil
}

// envia ou substitui o PDF do documento
func (d *DocumentService) Upload(id int64, file io.Reader) error {
	doc, err := d.documentRepository.GetById(id)
	if err != nil {
		return err
	}

	// confere a assinatura do conteúdo, não o nome nem o Content-Type enviados
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return err
	}
	if http.DetectContentType(head[:n]) != "application/pdf" {
		return invalid("Envie um arquivo PDF")
	}

	suffix := make([]byte, 16)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}
	key := fmt.Sprintf("%d-%s.pdf", id, hex.EncodeToString(suffix))

	if err := d.fileStorage.Save(key, io.MultiReader(bytes.NewReader(head[:n]), file)); err != nil {
		return err
	}

	if err := d.documentRepository.SetFileKey(id, key); err != nil {
		d.removeFile(&key)
		return err
	}

	// a versão anterior só sai depois que a nova está gravada e registrada
	d.removeFile(doc.FileKey)
	return nil
}

func (d *DocumentService) OpenFile(id int64) (*os.File, error) {
	doc, err := d.documentRepository.GetById(id)
	if err != nil {
		return nil, err
	}

	if doc.FileKey == nil {
		return nil, &NotFoundError{Message: "Documento sem arquivo"}
	}

	f, err := d.fileStorage.Open(*doc.FileKey)
	if errors.Is(err, os.ErrNotExist) {
		log.Printf("arquivo do documento %d não está no volume: %s", id, *doc.FileKey)
		return nil, &NotFoundError{Message: "Arquivo não encontrado"}
	}

	return f, err
}

// falha ao remover só deixa um arquivo órfão; não desfaz a operação
func (d *DocumentService) removeFile(key *string) {
	if key == nil {
		return
	}

	if err := d.fileStorage.Remove(*key); err != nil {
		log.Printf("não foi possível remover o arquivo %s: %v", *key, err)
	}
}

func (d *DocumentService) validate(doc *model.Document) error {
	doc.Description = strings.TrimSpace(doc.Description)

	if doc.Description == "" {
		return invalid("Description é obrigatório")
	}

	if doc.IdUser < 1 {
		return invalid("IdUser é obrigatório")
	}

	// pertence a exatamente um alvo
	if (doc.IdCompany == nil) == (doc.IdBuilding == nil) {
		return invalid("Informe IdCompany ou IdBuilding (somente um)")
	}

	docType, err := d.documentTypeRepository.GetById(doc.IdDocumentType)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return invalid("Tipo de documento não encontrado")
	}
	if err != nil {
		return err
	}

	if doc.IdCompany != nil && docType.Type != utils.Company {
		return invalid("Tipo de documento não se aplica a empresa")
	}

	if doc.IdBuilding != nil && docType.Type != utils.Building {
		return invalid("Tipo de documento não se aplica a imóvel")
	}

	return nil
}
