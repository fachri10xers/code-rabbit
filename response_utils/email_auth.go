package responseutils

import (
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
)

func GenerateEmailAuthDetailResponse(emailAuth *models.EmailAuth) servicemodel.EmailAuthResponse {
	return servicemodel.EmailAuthResponse{
		Username:        emailAuth.Username,
		IsEmailVerified: emailAuth.IsEmailVerified,
	}
}

func GenerateEmailAuthResponse(auth *models.Auth) (servicemodel.EmailLoginResponse, error) {
	authResponse, err := GenerateAuthResponse(auth.UID, nil)
	if err != nil {
		return servicemodel.EmailLoginResponse{}, err
	}

	return servicemodel.EmailLoginResponse{
		AuthResponse:    authResponse,
		IsEmailVerified: auth.EmailAuth.IsEmailVerified,
	}, nil
}

func GenerateRegisteredEmailAuthResponse(auth *models.Auth) (servicemodel.EmailRegisterResponse, error) {
	emailAuthResponse, err := GenerateEmailAuthResponse(auth)
	if err != nil {
		return servicemodel.EmailRegisterResponse{}, err
	}

	return servicemodel.EmailRegisterResponse{
		EmailLoginResponse: emailAuthResponse,
		UID:                auth.UID,
	}, nil
}
