package actions

import (
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"gorm.io/gorm"
)

type EmailAuthActionInterface interface {
	SaveEmailAuth(emailAuth *models.EmailAuth) error
}

type EmailAuthAction struct {
	db *gorm.DB
}

func NewEmailAuthAction(db *gorm.DB) EmailAuthActionInterface {
	return &EmailAuthAction{
		db: db,
	}
}

func (a *EmailAuthAction) SaveEmailAuth(emailAuth *models.EmailAuth) error {
	return a.db.Save(&emailAuth).Error
}
