package handlers

import (
	"net/http"
	"strings"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/internal/encryption"
	responseutils "github.com/fachri10xers/code-rabbit/response_utils"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	shopify_auth_service "github.com/fachri10xers/code-rabbit/services/shopify_auth"
	webhook_service "github.com/fachri10xers/code-rabbit/services/webhook"
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ShopifyAuthHandler struct {
	logger             *logrus.Logger
	shopifyAuthService shopify_auth_service.ShopifyAuthServiceInterface
	webhookService     webhook_service.WebhookServiceInterface
}

func NewShopifyAuthHandler(
	logger *logrus.Logger,
	shopifyAuthService shopify_auth_service.ShopifyAuthServiceInterface,
	webhookService webhook_service.WebhookServiceInterface,
) *ShopifyAuthHandler {
	return &ShopifyAuthHandler{
		logger:             logger,
		shopifyAuthService: shopifyAuthService,
		webhookService:     webhookService,
	}
}

func RegisterShopifyAuthRoute(route *gin.RouterGroup, handler *ShopifyAuthHandler) {
	route.POST("/register", handler.AuthCallback)
	route.POST("/login", handler.ShopifyLogin)
	route.GET("", handler.CheckStoreAuthorized)
}

func (h *ShopifyAuthHandler) AuthCallback(ctx *gin.Context) {
	shop, token, err := h.shopifyAuthService.AuthCallback(ctx, ctx.Request.URL)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("AuthCallback: error processing callback. Error: %v", err)
		return
	}

	auth, err := h.shopifyAuthService.CreateNewShopifyAuth(ctx, shop, token)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("AuthCallback: error creating new token entry for shop %v. Error: %v", shop, err)
	}

	if !utils.IsEmptyString(config.Get().Webhooks.CreatedAuth) {
		err = h.webhookService.SendAuthWebhook(ctx, config.Get().Webhooks.CreatedAuth, auth)
		if err != nil {
			h.logger.WithContext(ctx).Errorf("AuthCallback: error sending webhook for shop %v. Error: %v", shop, err)
		}
	}

	host := ctx.Query("host")
	redirectUrl := utils.GenerateShopifyCallbackRedirectUrl(host, config.Get().ShopifyConfig.Credentials[0].ApiKey)

	h.logger.WithContext(ctx).Infof("AuthCallback: redirecting shop %v to %v", shop, redirectUrl)

	ctx.Redirect(http.StatusFound, redirectUrl)
}

func (h *ShopifyAuthHandler) ShopifyLogin(ctx *gin.Context) {
	authorization := ctx.Request.Header.Get("authorization")
	if utils.IsEmptyString(authorization) {
		h.logger.WithContext(ctx).Errorf("ShopifyLogin: error getting authorization header. Error: missing authorization header")
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	if !strings.HasPrefix(authorization, "Bearer") {
		h.logger.WithContext(ctx).Errorf("ShopifyLogin: error getting authorization header. Error: missing authorization header")
		ctx.JSON(
			http.StatusBadRequest, servicemodel.ErrorResponse{
				Message:   "bad request",
				ErrorCode: http.StatusBadRequest,
			},
		)
		return
	}

	var currentApiKey *string
	tokenString := strings.TrimPrefix(authorization, "Bearer ")
	claims, currentApiKey, err := encryption.VerifyToken(tokenString)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("ShopifyLogin: error while verifying session token. Error: %v", err)
		ctx.JSON(
			http.StatusUnauthorized, servicemodel.ErrorResponse{
				Message:   err.Error(),
				ErrorCode: http.StatusUnauthorized,
			},
		)
		return
	}

	shop := strings.TrimPrefix(claims["dest"].(string), "https://")
	auth, err := h.shopifyAuthService.FetchAuthByShopName(ctx, shop)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("ShopifyLogin: error while getting auth for shop %v. Error: %v", shop, err)
		ctx.JSON(
			http.StatusUnauthorized, servicemodel.ErrorResponse{
				Message:   err.Error(),
				ErrorCode: http.StatusUnauthorized,
			},
		)
		return
	}

	if utils.IsEmptyString(auth.ShopifyAuth.AccessToken) {
		h.logger.WithContext(ctx).Errorf("ShopifyLogin: shop %v Unregistered. Error: %v", shop, err)
		ctx.JSON(http.StatusUnauthorized, servicemodel.ErrorResponse{
			Message:   "unregistered",
			ErrorCode: http.StatusUnauthorized,
		})
		return
	}

	response, err := responseutils.GenerateAuthResponse(auth.UID, currentApiKey)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("ShopifyLogin: error while generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(
			http.StatusInternalServerError, servicemodel.ErrorResponse{
				Message:   err.Error(),
				ErrorCode: http.StatusInternalServerError,
			},
		)
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *ShopifyAuthHandler) CheckStoreAuthorized(ctx *gin.Context) {
	shop := ctx.Query("shop")
	if utils.IsEmptyString(shop) {
		h.logger.WithContext(ctx).Errorf("CheckStoreAuthorized: error getting shop query parameter. Error: missing shop query parameter")
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	authUrl, err := h.shopifyAuthService.IsShopAuthorized(ctx, shop)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("CheckStoreAuthorized: error checking if shop %v is authorized. Error: %v", shop, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	if authUrl != nil {
		ctx.JSON(http.StatusOK, servicemodel.ShopifyAuthorizedURLResponse{
			AuthorizedURL: *authUrl,
			IsAuthorized:  false,
		})
	}

	ctx.JSON(http.StatusOK, servicemodel.ShopifyAuthorizedURLResponse{
		AuthorizedURL: *authUrl,
		IsAuthorized:  true,
	})
}
