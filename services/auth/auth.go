package auth_service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fachri10xers/code-rabbit/datalayer/actions"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"github.com/fachri10xers/code-rabbit/internal/encryption"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/sirupsen/logrus"
)

type AuthServiceInterface interface {
	GetAuthFromToken(ctx context.Context, token string) (*models.Auth, error)
	GetAuthFromUID(ctx context.Context, uid string) (*models.Auth, error)
	GetAuthFromEmail(ctx context.Context, email string) (*models.Auth, error)
	DeleteAuth(ctx context.Context, auth *models.Auth) error
	UpdateAuth(ctx context.Context, auth *models.Auth, request servicemodel.UpdateAuthRequest) error
}

type AuthService struct {
	logger     *logrus.Logger
	authAction actions.AuthActionInterface
}

func NewAuthService(
	logger *logrus.Logger,
	authAction actions.AuthActionInterface,
) AuthServiceInterface {
	return &AuthService{
		logger:     logger,
		authAction: authAction,
	}
}

func (s *AuthService) GetAuthFromToken(ctx context.Context, token string) (*models.Auth, error) {
	splitToken, err := encryption.DecryptToken(ctx, token)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GetAuthFromToken: error decrypt token. Error: %v", err)
		return nil, fmt.Errorf("invalid token")
	}

	expiry, err := time.Parse(time.RFC3339, splitToken[1])
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GetAuthFromToken: error parsing expiry token. Error: %v", err)
		return nil, fmt.Errorf("invalid token")
	}

	if time.Now().After(expiry) {
		s.logger.WithContext(ctx).Errorf("GetAuthFromToken: error token expired. Error: %v", err)
		return nil, fmt.Errorf("token expired")
	}

	auth, err := s.authAction.FetchAuthByUID(splitToken[0])
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GetAuthFromToken: error getting auth for uid %v. Error: %v", splitToken[0], err)
		return nil, fmt.Errorf("invalid token")
	}

	return auth, nil
}

func (s *AuthService) GetAuthFromUID(ctx context.Context, uid string) (*models.Auth, error) {
	auth, err := s.authAction.FetchAuthByUID(uid)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GetAuthFromUID: error getting auth for uid %v. Error: %v", uid, err)
		return nil, fmt.Errorf("invalid token")
	}

	return auth, nil
}

func (s *AuthService) GetAuthFromEmail(ctx context.Context, email string) (*models.Auth, error) {
	auth, err := s.authAction.FetchAuthByEmail(email)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("GetAuthFromEmail: error getting auth for email %v. Error: %v", email, err)
		return nil, errors.New("invalid email")
	}
	return auth, nil
}

func (s *AuthService) DeleteAuth(ctx context.Context, auth *models.Auth) error {
	if err := s.authAction.SoftDeleteAuth(auth); err != nil {
		s.logger.WithContext(ctx).Errorf("DeleteAuth: error deleting auth for email %v. Error: %v", auth.Email, err)
		return errors.New("error deleting auth")
	}

	return nil
}

func (s *AuthService) UpdateAuth(ctx context.Context, auth *models.Auth, request servicemodel.UpdateAuthRequest) error {
	if !utils.IsEmptyString(request.Email) {
		auth.Email = request.Email
	}

	if !utils.IsEmptyString(request.Password) {
		hashedPassword, err := utils.HashPassword(request.Password)
		if err != nil {
			s.logger.WithContext(ctx).Errorf("UpdateAuth: error hashing password. Error: %v", err)
			return errors.New("error hashing password")
		}

		auth.EmailAuth.Password = hashedPassword
	}

	err := s.authAction.UpdateAuth(auth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("UpdateAuth: error updating auth. Error: %v", err)
		return errors.New("error updating auth")
	}

	return err
}
