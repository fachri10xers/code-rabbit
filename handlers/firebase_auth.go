package handlers

import (
	"net/http"

	"github.com/fachri10xers/code-rabbit/config"
	responseutils "github.com/fachri10xers/code-rabbit/response_utils"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	firebase_auth_service "github.com/fachri10xers/code-rabbit/services/firebase_auth"
	webhook_service "github.com/fachri10xers/code-rabbit/services/webhook"
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type FirebaseAuthHandler struct {
	logger              *logrus.Logger
	firebaseAuthService firebase_auth_service.FirebaseAuthServiceInterface
	webhookService      webhook_service.WebhookServiceInterface
}

func NewFirebaseAuthHandler(
	logger *logrus.Logger,
	firebaseAuthService firebase_auth_service.FirebaseAuthServiceInterface,
	webhookService webhook_service.WebhookServiceInterface,
) *FirebaseAuthHandler {
	return &FirebaseAuthHandler{
		logger:              logger,
		firebaseAuthService: firebaseAuthService,
		webhookService:      webhookService,
	}
}

func RegisterFirebaseAuthRoute(route *gin.RouterGroup, handler *FirebaseAuthHandler) {
	route.POST("/login", handler.FirebaseLogin)
}

func (h *FirebaseAuthHandler) FirebaseLogin(ctx *gin.Context) {
	firebaseToken := ctx.GetHeader("auth-token")
	if firebaseToken == "" {
		h.logger.WithContext(ctx).Errorf("FirebaseLogin: error getting firebase token. Error: missing auth-token in request header")
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, isNewUser, err := h.firebaseAuthService.UpsertFirebaseAuth(ctx, firebaseToken)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("FirebaseLogin: error getting firebase auth. Error: %v", err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateAuthResponse(auth.UID, nil)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("FirebaseLogin: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	if isNewUser && !utils.IsEmptyString(config.Get().Webhooks.CreatedAuth) {
		err = h.webhookService.SendAuthWebhook(ctx, config.Get().Webhooks.CreatedAuth, auth)
		if err != nil {
			h.logger.WithContext(ctx).Errorf("FirebaseLogin: error sending webhook. Error: %v", err)
		}
	}

	ctx.JSON(http.StatusOK, response)
}
