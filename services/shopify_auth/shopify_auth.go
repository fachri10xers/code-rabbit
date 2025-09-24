package shopify_auth_service

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	goshopify "github.com/bold-commerce/go-shopify/v3"
	"github.com/fachri10xers/code-rabbit/datalayer/actions"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ShopifyAuthServiceInterface interface {
	AuthCallback(ctx context.Context, authUrl *url.URL) (string, string, error)
	CreateNewShopifyAuth(ctx context.Context, shopName, token string) (*models.Auth, error)
	FetchAuthByShopName(ctx context.Context, shopName string) (*models.Auth, error)
	IsShopAuthorized(ctx context.Context, shopName string) (*string, error)
}

type ShopifyAuthService struct {
	logger            *logrus.Logger
	shopifyClient     *goshopify.App
	authAction        actions.AuthActionInterface
	shopifyAuthAction actions.ShopifyAuthActionInterface
}

func NewShopifyAuthService(
	logger *logrus.Logger,
	shopifyClient *goshopify.App,
	authAction actions.AuthActionInterface,
	shopifyAuthAction actions.ShopifyAuthActionInterface,
) ShopifyAuthServiceInterface {
	return &ShopifyAuthService{
		logger:            logger,
		shopifyClient:     shopifyClient,
		authAction:        authAction,
		shopifyAuthAction: shopifyAuthAction,
	}
}

func (s *ShopifyAuthService) GenerateClient(ctx context.Context, shop, token string) *goshopify.Client {
	return goshopify.NewClient(*s.shopifyClient, shop, token)
}

func (s *ShopifyAuthService) AuthCallback(ctx context.Context, authUrl *url.URL) (string, string, error) {
	if ok, err := s.shopifyClient.VerifyAuthorizationURL(authUrl); !ok {
		s.logger.WithContext(ctx).Errorf("AuthCallback: invalid signature. Error: %v", err)
		return "", "", fmt.Errorf("invalid signature")
	}

	query := authUrl.Query()
	shopName := query.Get("shop")
	code := query.Get("code")

	token, err := s.shopifyClient.GetAccessToken(shopName, code)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("AuthCallback: error getting access token. Error: %v", err)
		return "", "", fmt.Errorf("error getting access token")
	}

	fmt.Printf("Token: %v", token)

	return shopName, token, nil
}

func (s *ShopifyAuthService) CreateNewShopifyAuth(ctx context.Context, shopName, token string) (*models.Auth, error) {
	client := s.GenerateClient(ctx, shopName, token)
	storeInfo, err := client.Shop.Get(nil)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateNewShopifyAuth: Error fetching store details for shop %v, Error: %v", shopName, err)
		return nil, fmt.Errorf("error fetching store details")
	}

	newAuth := models.Auth{
		Email: storeInfo.Email,
		ShopifyAuth: &models.ShopifyAuth{
			AccessToken:                     token,
			ShopifyID:                       storeInfo.ID,
			Name:                            storeInfo.Name,
			ShopOwner:                       storeInfo.ShopOwner,
			CustomerEmail:                   storeInfo.CustomerEmail,
			Address1:                        storeInfo.Address1,
			Address2:                        storeInfo.Address2,
			City:                            storeInfo.City,
			Country:                         storeInfo.Country,
			Zip:                             storeInfo.Zip,
			Phone:                           storeInfo.Phone,
			Province:                        storeInfo.Province,
			Currency:                        storeInfo.Currency,
			CountryCode:                     storeInfo.CountryCode,
			CountryName:                     storeInfo.CountryName,
			Domain:                          storeInfo.Domain,
			Latitude:                        storeInfo.Latitude,
			Longitude:                       storeInfo.Longitude,
			Timezone:                        storeInfo.Timezone,
			ProvinceCode:                    storeInfo.ProvinceCode,
			PasswordEnabled:                 storeInfo.PasswordEnabled,
			PrimaryLocale:                   storeInfo.PrimaryLocale,
			PrimaryLocationId:               storeInfo.PrimaryLocationId,
			MoneyFormat:                     storeInfo.MoneyFormat,
			MoneyWithCurrencyFormat:         storeInfo.MoneyWithCurrencyFormat,
			WeightUnit:                      storeInfo.WeightUnit,
			MyShopifyDomain:                 storeInfo.MyshopifyDomain,
			PlanName:                        storeInfo.PlanName,
			PlanDisplayName:                 storeInfo.PlanDisplayName,
			IanaTimezone:                    storeInfo.IanaTimezone,
			ForceSSL:                        storeInfo.ForceSSL,
			TaxShipping:                     storeInfo.TaxShipping,
			TaxesIncluded:                   storeInfo.TaxesIncluded,
			HasStorefront:                   storeInfo.HasStorefront,
			HasDiscounts:                    storeInfo.HasDiscounts,
			HasGiftcards:                    storeInfo.HasGiftcards,
			SetupRequire:                    storeInfo.SetupRequire,
			CountyTaxes:                     storeInfo.CountyTaxes,
			CheckoutAPISupported:            storeInfo.CheckoutAPISupported,
			Source:                          storeInfo.Source,
			GoogleAppsDomain:                storeInfo.GoogleAppsDomain,
			GoogleAppsLoginEnabled:          storeInfo.GoogleAppsLoginEnabled,
			MoneyInEmailsFormat:             storeInfo.MoneyInEmailsFormat,
			MoneyWithCurrencyInEmailsFormat: storeInfo.MoneyWithCurrencyInEmailsFormat,
			EligibleForPayments:             storeInfo.EligibleForPayments,
			RequiresExtraPaymentsAgreement:  storeInfo.RequiresExtraPaymentsAgreement,
			PreLaunchEnabled:                storeInfo.PreLaunchEnabled,
		},
	}

	err = s.authAction.SaveAuth(&newAuth)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("CreateNewShopifyAuth: error saving new auth details. Error: %v", err)
		return nil, fmt.Errorf("error saving new auth")
	}

	return &newAuth, nil
}

func (s *ShopifyAuthService) FetchAuthByShopName(ctx context.Context, shopName string) (*models.Auth, error) {
	shopifyAuth, err := s.shopifyAuthAction.FetchShopifyAuthByShopName(shopName)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("FetchAuthByShopName: error fetching shopify auth for shop %v. Error: %v", shopName, err)
		return nil, fmt.Errorf("error fetching shopify auth")
	}

	auth, err := s.authAction.FetchAuthByUID(shopifyAuth.AuthID)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("FetchAuthByShopName: error fetching auth for shop %v. Error: %v", shopName, err)
		return nil, fmt.Errorf("error fetching auth")
	}

	return auth, nil
}

func (s *ShopifyAuthService) IsShopAuthorized(ctx context.Context, shopName string) (*string, error) {
	shopifyAuth, err := s.shopifyAuthAction.FetchShopifyAuthByShopName(shopName)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		s.logger.WithContext(ctx).Errorf("FetchAuthByShopName: error fetching shopify auth for shop %v. Error: %v", shopName, err)
		return nil, fmt.Errorf("error fetching shopify auth")
	}

	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		authUrl := s.shopifyClient.AuthorizeUrl(shopName, "nonce")
		return &authUrl, nil
	}

	if utils.IsEmptyString(shopifyAuth.AccessToken) {
		authUrl := s.shopifyClient.AuthorizeUrl(shopName, "nonce")
		return &authUrl, nil
	}

	return nil, nil
}
