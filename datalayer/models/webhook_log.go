package models

import (
	"encoding/json"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/jinzhu/gorm/dialects/postgres"
)

type WebhookLog struct {
	WebhookTopic config.WebhookTopic `gorm:"type:varchar(50);"`
	WebhookURL   string              `gorm:"type:varchar(200);"`
	ResponseCode int                 `gorm:"type:int;"`
	RequestBody  postgres.Jsonb      `gorm:"type:JSONB"`
	ResponseBody postgres.Jsonb      `gorm:"type:JSONB"`
}

func (m *WebhookLog) SetRequestBody(value []byte) {
	m.RequestBody.RawMessage = value
}

func (m *WebhookLog) SetResponseBody(value []byte) {
	m.ResponseBody.RawMessage = value
}

func (m *WebhookLog) GetRequestBody() (map[string]any, error) {
	var result map[string]any
	err := json.Unmarshal(m.RequestBody.RawMessage, &result)
	return result, err
}

func (m *WebhookLog) GetResponseBody() (map[string]any, error) {
	var result map[string]any
	err := json.Unmarshal(m.ResponseBody.RawMessage, &result)
	return result, err
}
