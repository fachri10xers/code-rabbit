package email_auth_service

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/datalayer/actions"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	email_service "github.com/fachri10xers/code-rabbit/services/email"
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/sirupsen/logrus"
)

type EmailAuthServiceInterface interface {
	CreateEmailAuthAndOTP(ctx context.Context, request servicemodel.EmailRegisterRequest) (*models.Auth, error)
	CreateEmailAuthAndSendCred(ctx context.Context, request servicemodel.EmailInviteRequest) (*models.Auth, error)
	CreateNewAuth(ctx context.Context, request servicemodel.EmailRegisterRequest) (*models.Auth, error)
	VerifyOTP(ctx context.Context, code, email string) (*models.Auth, error)
	VerifyEmailAuth(ctx context.Context, code, email string) (*models.Auth, error)
	VerifyEmailUsernameAuth(ctx context.Context, code, email, username string) (*models.Auth, error)
	VerifyEmailPassword(ctx context.Context, email, password string) (*models.Auth, error)
	VerifyUsernamePassword(ctx context.Context, username, password string) (*models.Auth, error)
	UpdatePassword(ctx context.Context, emailAuth *models.EmailAuth, newPassword string) error
	ResendOTP(ctx context.Context, email string) error
	VerifyOTPWithUsername(ctx context.Context, code, email, username string) (*models.Auth, error)
	GetAuthByEmail(ctx context.Context, email string) (*models.Auth, error)
}

type EmailAuthService struct {
	logger          *logrus.Logger
	authAction      actions.AuthActionInterface
	emailAuthAction actions.EmailAuthActionInterface
	otpAction       actions.OTPActionInterface
	emailService    email_service.EmailServiceInterface
}

func NewEmailAuthService(
	logger *logrus.Logger,
	authAction actions.AuthActionInterface,
	emailAuthAction actions.EmailAuthActionInterface,
	otpAction actions.OTPActionInterface,
	emailService email_service.EmailServiceInterface,
) EmailAuthServiceInterface {
	return &EmailAuthService{
		logger:          logger,
		authAction:      authAction,
		emailAuthAction: emailAuthAction,
		otpAction:       otpAction,
		emailService:    emailService,
	}
}

func (s *EmailAuthService) CreateNewAuth(ctx context.Context, request servicemodel.EmailRegisterRequest) (*models.Auth, error) {
	// auth, err := s.authAction.FetchAuthByEmail(request.Email)
	// if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
	// 	s.logger.WithContext(ctx).Errorf("CreateNewAuth: error fetching auth. Error: %v", err)
	// 	return nil, errors.New("error fetching auth")
	// }

	// if auth != nil {
	// 	s.logger.WithContext(ctx).Errorf("CreateNewAuth: email %v already exists. Error: %v", request.Email, err)
	// 	return nil, errors.New("email already exists")
	// }

	hashedPassword, err := utils.HashPassword(request.Password)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateNewAuth: error generating password. Error: %v", err)
		return nil, errors.New("error generating password")
	}

	newAuth := models.Auth{
		Email: strings.ToLower(request.Email),
		EmailAuth: &models.EmailAuth{
			Username:        request.Username,
			Password:        hashedPassword,
			IsEmailVerified: false,
		},
	}

	err = s.authAction.SaveAuth(&newAuth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateNewAuth: error saving new auth. Error: %v", err)
		return nil, errors.New("error saving new auth")
	}

	return &newAuth, nil
}

func (s *EmailAuthService) CreateEmailAuthAndOTP(ctx context.Context, request servicemodel.EmailRegisterRequest) (*models.Auth, error) {
	newAuth, err := s.CreateNewAuth(ctx, request)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateEmailAuthAndOTP: error creating new auth. Error: %v", err)
		return nil, err
	}

	err = s.GenerateAndSendOTPEmail(ctx, newAuth.Email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateEmailAuthAndOTP: error sending otp email for email %v. Error: %v", newAuth.Email, err)
		return nil, errors.New("error sending otp email")
	}

	return newAuth, nil
}

func (s *EmailAuthService) CreateEmailAuthAndSendCred(ctx context.Context, request servicemodel.EmailInviteRequest) (*models.Auth, error) {
	var newEmailAuth servicemodel.EmailRegisterRequest
	newEmailAuth.Email = request.Email
	newEmailAuth.Username = request.Username
	newEmailAuth.Password = utils.RandStringBytesRmndr(config.Get().Auth.GeneratedPasswordLength)

	newAuth, err := s.CreateNewAuth(ctx, newEmailAuth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateEmailAuthAndSendCred: error creating new auth. Error: %v", err)
		return nil, err
	}

	authLink := config.Get().Auth.AuthLink
	if !utils.IsEmptyString(request.AuthLink) {
		authLink = request.AuthLink
	}

	err = s.emailService.SendInvitationEmail(ctx, newEmailAuth.Email, newEmailAuth.Password, authLink)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateEmailAuthAndSendCred: error sending invitation email for email %v. Error: %v", newAuth.Email, err)
		return nil, errors.New("error sending invitation email")
	}

	return newAuth, nil
}

func (s *EmailAuthService) GenerateOTP(length int) (string, error) {
	buffer := make([]byte, length)
	_, err := rand.Read(buffer)
	if err != nil {
		return "", err
	}

	otpCharsLength := len(config.OtpChars)
	for i := 0; i < length; i++ {
		buffer[i] = config.OtpChars[int(buffer[i])%otpCharsLength]
	}

	return string(buffer), nil
}

func (s *EmailAuthService) GenerateAndSendOTPEmail(ctx context.Context, email string) error {
	otpCode, err := s.GenerateOTP(config.Get().OTPConfig.MaxCharacters)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GenerateAndSendOTPEmail: error generating otp code for email %v. Error: %v", email, err)
		return errors.New("error generating otp")
	}

	otp := models.OTP{
		Email:  strings.ToLower(email),
		Code:   otpCode,
		IsUsed: false,
	}

	err = s.otpAction.SaveOTP(&otp)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GenerateAndSendOTPEmail: error saving new otp for email %v. Error: %v", email, err)
		return errors.New("error saving new otp")
	}

	err = s.emailService.SendOTPVerificationEmail(ctx, otpCode, email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GenerateAndSendOTPEmail: error sending otp %v to email %v. Error: %v", otpCode, email, err)
	}

	return nil
}

func (s *EmailAuthService) VerifyOTP(ctx context.Context, code, email string) (*models.Auth, error) {
	err := s.VerifyOTPCode(ctx, code, email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyOTP: error verifying otp code %v. Error: %v", code, err)
		return nil, err
	}

	auth, err := s.authAction.FetchAuthByEmail(email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyOTP: error fetching auth by email %v. Error: %v", email, err)
		return nil, errors.New("error fetching auth")
	}

	if auth.EmailAuth != nil {
		auth.EmailAuth.IsEmailVerified = true
		err = s.emailAuthAction.SaveEmailAuth(auth.EmailAuth)
		if err != nil {
			s.logger.WithContext(ctx).Errorf("VerifyOTP: error saving email auth for email %v. Error: %v", email, err)
			return nil, errors.New("error saving email auth")
		}
	}

	return auth, nil
}

func (s *EmailAuthService) VerifyOTPWithUsername(ctx context.Context, code, email, username string) (*models.Auth, error) {
	err := s.VerifyOTPCode(ctx, code, email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyOTPWithUsername: error verifying otp code %v. Error: %v", code, err)
		return nil, err
	}

	auth, err := s.authAction.FetchAuthByUsername(username)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyOTPWithUsername: error fetching auth by username %v. Error: %v", username, err)
		return nil, errors.New("error fetching auth")
	}

	if auth.EmailAuth != nil {
		auth.EmailAuth.IsEmailVerified = true
		err = s.emailAuthAction.SaveEmailAuth(auth.EmailAuth)
		if err != nil {
			s.logger.WithContext(ctx).Errorf("VerifyOTPWithUsername: error saving email auth for email %v. Error: %v", email, err)
			return nil, errors.New("error saving email auth")
		}
	}

	return auth, nil
}

func (s *EmailAuthService) VerifyEmailAuth(ctx context.Context, code, email string) (*models.Auth, error) {
	auth, err := s.VerifyOTP(ctx, code, email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyEmailAuth: error verifying otp %v for email %v. Error: %v", code, email, err)
		return nil, errors.New("error verifying otp")
	}

	auth.EmailAuth.IsEmailVerified = true
	err = s.emailAuthAction.SaveEmailAuth(auth.EmailAuth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyEmailAuth: error saving email auth for email %v. Error: %v", email, err)
		return nil, errors.New("error saving email auth")
	}

	return auth, nil
}

func (s *EmailAuthService) VerifyEmailUsernameAuth(ctx context.Context, code, email, username string) (*models.Auth, error) {
	auth, err := s.VerifyOTPWithUsername(ctx, code, email, username)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyEmailUsernameAuth: error verifying otp %v for username %v. Error: %v", code, username, err)
		return nil, errors.New("error verifying otp")
	}

	auth.EmailAuth.IsEmailVerified = true
	err = s.emailAuthAction.SaveEmailAuth(auth.EmailAuth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyEmailUsernameAuth: error saving email auth for username %v. Error: %v", username, err)
		return nil, errors.New("error saving email auth")
	}

	return auth, nil
}

func (s *EmailAuthService) VerifyOTPCode(ctx context.Context, code, email string) error {
	otp, err := s.otpAction.FetchOTPByCode(code)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyOTPCode: error getting otp code %v. Error: %v", code, err)
		return errors.New("error getting otp")
	}

	if otp.IsUsed {
		s.logger.WithContext(ctx).Errorf("VerifyOTPCode: otp code %v for email %v is expired", code, email)
		return errors.New("otp code is expired")
	}

	if otp.Email != email {
		s.logger.WithContext(ctx).Errorf("VerifyOTPCode: otp code %v is not valid for email %v", code, email)
		return errors.New("otp code is not valid")
	}

	otp.IsUsed = true
	err = s.otpAction.SaveOTP(otp)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyOTPCode: error updating otp code %v. Error: %v", code, err)
		return errors.New("error updating otp")
	}

	return nil
}

func (s *EmailAuthService) VerifyEmailPassword(ctx context.Context, email, password string) (*models.Auth, error) {
	auth, err := s.authAction.FetchAuthByEmail(email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyEmailPassword: error fetching auth by email %v. Error: %v", email, err)
		return nil, errors.New("error fetching auth")
	}

	err = utils.VerifyPassword(password, auth.EmailAuth.Password)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyEmailPassword: error verifying password for email %v. Error: %v", email, err)
		return nil, errors.New("error verifying password")
	}

	return auth, nil
}

func (s *EmailAuthService) VerifyUsernamePassword(ctx context.Context, username, password string) (*models.Auth, error) {
	auth, err := s.authAction.FetchAuthByUsername(username)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyUsernamePassword: error fetching auth by username %v. Error: %v", username, err)
		return nil, errors.New("error fetching auth")
	}

	err = utils.VerifyPassword(password, auth.EmailAuth.Password)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("VerifyUsernamePassword: error verifying password for username %v. Error: %v", username, err)
		return nil, errors.New("error verifying password")
	}

	return auth, nil
}

func (s *EmailAuthService) ResendOTP(ctx context.Context, email string) error {
	rateLimitTime := time.Now().Add(time.Duration(config.Get().OTPConfig.RateLimit) * time.Second * -1)
	isRateLimit, err := s.otpAction.IsRateLimit(email, rateLimitTime)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("ResendOTP: error checking rate limit for email %v. Error: %v", email, err)
		return errors.New("error checking rate limit")
	}

	if isRateLimit {
		s.logger.WithContext(ctx).Errorf("ResendOTP: rate limit exceeded for email %v", email)
		return errors.New("error rate limit exceeded")
	}

	err = s.otpAction.MarkAllIsUsed(email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("ResendOTP: error marking otp as used for email %v. Error: %v", email, err)
		return errors.New("error marking otp as used")
	}

	err = s.GenerateAndSendOTPEmail(ctx, email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("ResendOTP: error sending otp email for email %v. Error: %v", email, err)
		return errors.New("error sending otp email")
	}

	return nil
}

func (s EmailAuthService) UpdatePassword(ctx context.Context, emailAuth *models.EmailAuth, newPassword string) error {
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("UpdatePassword: error hashing password. Error: %v", err)
		return errors.New("error hashing password")
	}

	emailAuth.Password = hashedPassword
	err = s.emailAuthAction.SaveEmailAuth(emailAuth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("UpdatePassword: error saving email auth. Error: %v", err)
		return errors.New("error saving email auth")
	}

	return nil
}

func (s EmailAuthService) GetAuthByEmail(
	ctx context.Context,
	email string,
) (*models.Auth, error) {
	auth, err := s.authAction.FetchAuthByEmail(email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GetAuthByEmail: error fetching auth by email %v. Error: %v", email, err)
		return nil, errors.New("error fetching auth")
	}

	return auth, nil
}
