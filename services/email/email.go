package email_service

import (
	"context"
	"fmt"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/keighl/postmark"
	"github.com/sirupsen/logrus"
)

type EmailService struct {
	logger *logrus.Logger
	client *postmark.Client
}

type EmailServiceInterface interface {
	SendOTPVerificationEmail(ctx context.Context, OTP, userEmail string) error
	SendInvitationEmail(ctx context.Context, userEmail, password, link string) error
}

func NewEmailService(
	logger *logrus.Logger,
	client *postmark.Client,
) EmailServiceInterface {
	return &EmailService{
		logger: logger,
		client: client,
	}
}

func (es *EmailService) getTemplateId(templateName string) (int64, error) {
	templateId := config.Get().Postmark.TemplateIdMap[templateName]

	if templateId == 0 {
		return 0, fmt.Errorf("%v not found", templateName)
	}

	return templateId, nil
}

func (es *EmailService) emailAddressWithName(email string, name string) string {
	return fmt.Sprintf("%v <%v>", name, email)
}

func (es *EmailService) setupEmail(
	userEmail string,
	userName string,
	templateData map[string]interface{},
	templateId int64,
) postmark.TemplatedEmail {
	email := postmark.TemplatedEmail{
		From:          es.emailAddressWithName(config.Get().Postmark.AdminEmail, config.Get().Postmark.AdminName),
		To:            es.emailAddressWithName(userEmail, userName),
		TemplateModel: templateData,
		TemplateId:    templateId,
	}
	return email
}

func (es *EmailService) SendOTPVerificationEmail(ctx context.Context, OTP, userEmail string) error {
	templateName := "otp-email"
	templateId, err := es.getTemplateId(templateName)
	if err != nil {
		es.logger.WithContext(ctx).
			Errorf("SendOTPVerificationEmail: failed fetching template with name %v. Error: %v", templateName, err)
		return fmt.Errorf("error getting email template")
	}

	templateData := make(map[string]interface{})
	templateData["otp_code"] = OTP

	email := es.setupEmail(userEmail, "", templateData, templateId)

	emailResponse, err := es.client.SendTemplatedEmail(email)
	if err != nil {
		es.logger.WithContext(ctx).
			Errorf("SendOTPVerificationEmail: failed to send otp email. Error: %v", err)
		return fmt.Errorf("error sending OTP email")
	}

	es.logger.WithContext(ctx).Infof("SendOTPVerificationEmail: email sent to %v with response %v", userEmail, emailResponse)

	return nil
}

func (es *EmailService) SendInvitationEmail(ctx context.Context, userEmail, password, link string) error {
	templateName := "invitation-email"
	templateId, err := es.getTemplateId(templateName)
	if err != nil {
		es.logger.WithContext(ctx).
			Errorf("SendInvitationEmail: failed fetching template with name %v. Error: %v", templateName, err)
		return fmt.Errorf("error getting email template")
	}

	templateData := make(map[string]interface{})
	templateData["email"] = userEmail
	templateData["password"] = password
	templateData["auth_link"] = link

	email := es.setupEmail(userEmail, "", templateData, templateId)

	emailResponse, err := es.client.SendTemplatedEmail(email)
	if err != nil {
		es.logger.WithContext(ctx).
			Errorf("SendInvitationEmail: failed to send email. Error: %v", err)
		return fmt.Errorf("error sending email")
	}

	es.logger.WithContext(ctx).Infof("SendInvitationEmail: email sent to %v with response %v", userEmail, emailResponse)

	return nil
}
