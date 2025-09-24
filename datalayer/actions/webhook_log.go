package actions

import (
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"gorm.io/gorm"
)

type WebhookLogActionInterface interface {
	SaveWebhookLog(webhookLog *models.WebhookLog) error
}

type WebhookLogAction struct {
	db *gorm.DB
}

func NewWebhookLogAction(db *gorm.DB) WebhookLogActionInterface {
	return &WebhookLogAction{
		db: db,
	}
}

func (w *WebhookLogAction) SaveWebhookLog(webhookLog *models.WebhookLog) error {
	return w.db.Save(&webhookLog).Error
}
