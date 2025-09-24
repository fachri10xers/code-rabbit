package handlers

import (
	"net/http"

	"github.com/fachri10xers/code-rabbit/datalayer/models"
	responseutils "github.com/fachri10xers/code-rabbit/response_utils"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	auth_service "github.com/fachri10xers/code-rabbit/services/auth"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type AuthHandler struct {
	logger      *logrus.Logger
	authService auth_service.AuthServiceInterface
}

func NewAuthHandler(
	logger *logrus.Logger,
	authService auth_service.AuthServiceInterface,
) *AuthHandler {
	return &AuthHandler{
		logger:      logger,
		authService: authService,
	}
}

func RegisterAuthRoute(router *gin.RouterGroup, handler *AuthHandler) {
	router.GET("", handler.DecodeAndVerifyAuthToken)
	router.DELETE("members", handler.DeleteMember)
	router.GET("/:uid/token", handler.GetTokenFromUID)
	router.DELETE("/:uid", handler.DeleteByUID)
}

func RegisterSecureAuthRoute(router *gin.RouterGroup, handler *AuthHandler) {
	router.DELETE("", handler.Delete)
	router.PUT("", handler.UpdateAuth)
}

func (h *AuthHandler) DecodeAndVerifyAuthToken(ctx *gin.Context) {
	authToken := ctx.GetHeader("auth-token")
	if authToken == "" {
		h.logger.WithContext(ctx).Errorf("DecodeAndVerifyAuthToken: error getting token. Error: missing auth-token in request header")
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.authService.GetAuthFromToken(ctx, authToken)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("DecodeAndVerifyAuthToken: error getting auth from token. Error: %v", err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateAuthDetailResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("DecodeAndVerifyAuthToken: error generating auth detail response. Error: %v", err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}
func (h *AuthHandler) Delete(ctx *gin.Context) {
	authCtx, ok := ctx.Get("auth")
	if !ok {
		h.logger.WithContext(ctx).Errorf("Delete: error getting auth from context. Error: auth ctx not found")
		ctx.JSON(http.StatusUnauthorized, servicemodel.ErrorResponse{
			Message:   "unauthorized",
			ErrorCode: http.StatusUnauthorized,
		})
		return
	}
	auth := authCtx.(*models.Auth)

	err := h.authService.DeleteAuth(ctx, auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("Delete: error deleting auth for email %v. Error: %v", auth.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, servicemodel.SuccessResponse{
		Message:     "account deleted",
		SuccessCode: http.StatusOK,
	})
}

func (h *AuthHandler) DeleteMember(ctx *gin.Context) {
	var request servicemodel.DeleteMemberRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("DeleteMember: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.authService.GetAuthFromEmail(ctx, request.Email)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("DeleteMember: error getting auth for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	err = h.authService.DeleteAuth(ctx, auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("DeleteMember: error deleting auth for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, servicemodel.SuccessResponse{
		Message:     "account deleted",
		SuccessCode: http.StatusOK,
	})
}

func (h *AuthHandler) DeleteByUID(ctx *gin.Context) {
	uid := ctx.Param("uid")
	auth, err := h.authService.GetAuthFromUID(ctx, uid)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("DeleteMember: error getting auth for uid %v. Error: %v", uid, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	err = h.authService.DeleteAuth(ctx, auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("DeleteMember: error deleting auth for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, servicemodel.SuccessResponse{
		Message:     "account deleted",
		SuccessCode: http.StatusOK,
	})
}

func (h *AuthHandler) UpdateAuth(ctx *gin.Context) {
	authCtx, ok := ctx.Get("auth")
	if !ok {
		h.logger.WithContext(ctx).Errorf("UpdateAuth: error getting auth from context. Error: auth ctx not found")
		ctx.JSON(http.StatusUnauthorized, servicemodel.ErrorResponse{
			Message:   "unauthorized",
			ErrorCode: http.StatusUnauthorized,
		})
		return
	}
	auth := authCtx.(*models.Auth)

	var request servicemodel.UpdateAuthRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("UpdateAuth: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	err = h.authService.UpdateAuth(ctx, auth, request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("UpdateAuth: error updating auth. Error: %v", err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, servicemodel.SuccessResponse{
		Message:     "account updated",
		SuccessCode: http.StatusOK,
	})
}

func (h *AuthHandler) GetTokenFromUID(ctx *gin.Context) {
	uid := ctx.Param("uid")
	if uid == "" {
		h.logger.WithContext(ctx).Errorf("GetTokenFromUID: error getting uid. Error: missing uid in request parameter")
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.authService.GetAuthFromUID(ctx, uid)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("GetTokenFromUID: error getting auth from uid %v. Error: %v", uid, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("GetTokenFromUID: error generating token for uid %v. Error: %v", uid, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}
