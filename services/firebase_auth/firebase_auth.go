package firebase_auth_service

import (
	"context"
	"errors"

	"firebase.google.com/go/auth"
	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/datalayer/actions"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type FirebaseAuthServiceInterface interface {
	UpsertFirebaseAuth(ctx context.Context, token string) (*models.Auth, config.IsNewUser, error)
}

type FirebaseAuthService struct {
	logger             *logrus.Logger
	firebaseClient     *auth.Client
	firebaseAuthAction actions.FirebaseAuthActionInterface
	authAction         actions.AuthActionInterface
}

func NewFirebaseAuthService(
	logger *logrus.Logger,
	firebaseClient *auth.Client,
	firebaseAuthAction actions.FirebaseAuthActionInterface,
	authAction actions.AuthActionInterface,
) FirebaseAuthServiceInterface {
	return &FirebaseAuthService{
		logger:             logger,
		firebaseClient:     firebaseClient,
		firebaseAuthAction: firebaseAuthAction,
		authAction:         authAction,
	}
}

func (s *FirebaseAuthService) UpsertFirebaseAuth(ctx context.Context, token string) (*models.Auth, config.IsNewUser, error) {
	isNewUser := false
	authToken, err := s.firebaseClient.VerifyIDTokenAndCheckRevoked(ctx, token)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("UpsertFirebaseAuth: error verifying token. Error: %v", err)
		return nil, isNewUser, errors.New("error verifying token")
	}

	firebaseAuth, err := s.firebaseAuthAction.FetchFirebaseAuthWithUID(authToken.UID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.logger.WithContext(ctx).Errorf("UpsertFirebaseAuth: error getting firebase auth. Error: %v", err)
		return nil, isNewUser, errors.New("error getting firebase auth")
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		firebaseUser, err := s.firebaseClient.GetUser(ctx, authToken.UID)
		if err != nil {
			s.logger.WithContext(ctx).Errorf("UpsertFirebaseAuth: error getting firebase user. Error: %v", err)
			return nil, isNewUser, errors.New("error getting firebase user")
		}

		newAuth := &models.Auth{
			Email: firebaseUser.Email,
			FirebaseAuth: &models.FirebaseAuth{
				FirebaseUID: firebaseUser.UID,
				DisplayName: firebaseUser.DisplayName,
				PhoneNumber: firebaseUser.PhoneNumber,
				PhotoURL:    firebaseUser.PhotoURL,
				ProviderID:  firebaseUser.ProviderID,
			},
		}

		err = s.authAction.SaveAuth(newAuth)
		if err != nil {
			s.logger.WithContext(ctx).Errorf("UpsertFirebaseAuth: error saving auth. Error: %v", err)
			return nil, isNewUser, errors.New("error saving auth")
		}

		firebaseAuth = newAuth.FirebaseAuth
		isNewUser = true
	}

	auth, err := s.authAction.FetchAuthByUID(firebaseAuth.AuthID)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("UpsertFirebaseAuth: error getting auth. Error: %v", err)
		return nil, isNewUser, errors.New("error getting auth")
	}

	// if isNewUser && !utils.IsEmptyString(config.Get().Webhooks.CreatedAuth) {
	// 	err = s.webhookService.SendAuthWebhook(ctx, config.Get().Webhooks.CreatedAuth, auth)
	// 	if err != nil {
	// 		s.logger.WithContext(ctx).Errorf("UpsertFirebaseAuth: error sending webhook. Error: %v", err)
	// 	}
	// }

	return auth, isNewUser, nil
}
