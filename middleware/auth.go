package middleware

import (
	"net/http"

	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	auth_service "github.com/fachri10xers/code-rabbit/services/auth"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type AuthMiddleware struct {
	logger      *logrus.Logger
	authService auth_service.AuthServiceInterface
}

func NewAuthMiddleware(logger *logrus.Logger, authService auth_service.AuthServiceInterface) *AuthMiddleware {
	return &AuthMiddleware{
		logger:      logger,
		authService: authService,
	}
}

func (m *AuthMiddleware) VerifyAuthToken(ctx *gin.Context) {
	authToken := ctx.GetHeader("auth-token")
	if authToken == "" {
		m.logger.WithContext(ctx).Errorf("VerifyAuthToken: error getting token. Error: missing auth-token in request header")
		ctx.AbortWithStatusJSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := m.authService.GetAuthFromToken(ctx, authToken)
	if err != nil {
		m.logger.WithContext(ctx).Errorf("VerifyAuthToken: error getting auth from token. Error: %v", err)
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, servicemodel.ErrorResponse{
			Message:   "unregistered",
			ErrorCode: http.StatusUnauthorized,
		})
		return
	}

	ctx.Set("auth", auth)
	ctx.Next()
}
