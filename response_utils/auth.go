package responseutils

import (
	"strings"
	"time"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"github.com/fachri10xers/code-rabbit/internal/encryption"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
)

func GenerateAuthToken(uid string, shopifyKey *string) (time.Time, string, error) {
	key := []byte(config.Get().Auth.SecretKey)
	expiry := time.Now().Add(time.Hour * config.Get().Auth.TokenExpiry)
	defaultKey := []string{uid, expiry.Format(time.RFC3339)}
	if shopifyKey != nil {
		defaultKey = append(defaultKey, *shopifyKey)
	}
	authTokenString := strings.Join(defaultKey, config.Delimiter)
	token, err := encryption.Encrypt(key, []byte(authTokenString))
	return expiry, token, err
}

func GenerateAuthResponse(uid string, shopifyKey *string) (servicemodel.AuthResponse, error) {
	expiry, token, err := GenerateAuthToken(uid, shopifyKey)
	if err != nil {
		return servicemodel.AuthResponse{}, err
	}
	return servicemodel.AuthResponse{
		AuthToken: token,
		Expiry:    expiry,
	}, nil
}

func GenerateAuthDetailResponse(auth *models.Auth) (servicemodel.AuthDetailResponse, error) {
	response := servicemodel.AuthDetailResponse{
		Email:                auth.Email,
		UID:                  auth.UID,
		EmailAuthResponse:    nil,
		FirebaseAuthResponse: nil,
		ShopifyAuthResponse:  nil,
	}

	if auth.EmailAuth != nil {
		emailAuthResponse := GenerateEmailAuthDetailResponse(auth.EmailAuth)
		response.EmailAuthResponse = &emailAuthResponse
	}

	if auth.FirebaseAuth != nil {
		firebaseAuthResponse := GenerateFirebaseAuthResponse(auth.FirebaseAuth)
		response.FirebaseAuthResponse = &firebaseAuthResponse
	}

	if auth.ShopifyAuth != nil {
		shopifyAuthResponse, err := GenerateShopifyAuthResponse(auth.ShopifyAuth)
		if err != nil {
			return response, err
		}
		response.ShopifyAuthResponse = &shopifyAuthResponse
	}

	return response, nil
}
