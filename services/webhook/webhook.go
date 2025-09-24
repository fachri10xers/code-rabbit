package webhook_service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/datalayer/actions"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	responseutils "github.com/fachri10xers/code-rabbit/response_utils"
	"github.com/sirupsen/logrus"
)

type WebhookServiceInterface interface {
	SendAuthWebhook(ctx context.Context, url string, bodydata *models.Auth) error
}

type WebhookService struct {
	logger           *logrus.Logger
	webhookLogAction actions.WebhookLogActionInterface
}

func NewWebhookService(
	logger *logrus.Logger,
	webhookLogAction actions.WebhookLogActionInterface,
) WebhookServiceInterface {
	return &WebhookService{
		logger:           logger,
		webhookLogAction: webhookLogAction,
	}
}

func (s *WebhookService) SendAuthWebhook(ctx context.Context, url string, auth *models.Auth) error {
	contentType := "application/json"

	bodyData, err := responseutils.GenerateAuthDetailResponse(auth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("SendAuthWebhook: error generating webhook body. Error: %v", err)
		return fmt.Errorf("error generating webhook body")
	}

	bodyJson, err := json.Marshal(bodyData)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("SendAuthWebhook: error marshalling webhook body. Error: %v", err)
		return fmt.Errorf("error marshalling webhook body")
	}

	resp, err := http.Post(url, contentType, bytes.NewBuffer(bodyJson))
	if err != nil {
		s.logger.WithContext(ctx).Errorf("SendAuthWebhook: error sending webhook to %v, with body %v", url, bodyJson)
		return fmt.Errorf("error sending webhook")
	}
	defer resp.Body.Close()

	responseBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("SendAuthWebhook: error reading webhook response. Error: %v", err)
		return fmt.Errorf("error reading webhook response")
	}

	webhookLogData := models.WebhookLog{
		WebhookTopic: config.WebhookTopicCreatedAuth,
		WebhookURL:   url,
		ResponseCode: resp.StatusCode,
	}

	webhookLogData.SetRequestBody(bodyJson)
	webhookLogData.SetResponseBody(responseBody)

	err = s.webhookLogAction.SaveWebhookLog(&webhookLogData)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("SendAuthWebhook: error saving webhook log. Error: %v", err)
		return fmt.Errorf("error saving webhook log")
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		s.logger.WithContext(ctx).Errorf("SendAuthWebhook: error webhook response from %v", bodyJson)
		return fmt.Errorf("error webhook response")
	}

	return nil
}
