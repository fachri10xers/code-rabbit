package handlers

import (
	"net/http"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	responseutils "github.com/fachri10xers/code-rabbit/response_utils"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	email_auth_service "github.com/fachri10xers/code-rabbit/services/email_auth"
	webhook_service "github.com/fachri10xers/code-rabbit/services/webhook"
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type EmailAuthHandler struct {
	logger           *logrus.Logger
	emailAuthService email_auth_service.EmailAuthServiceInterface
	webhookService   webhook_service.WebhookServiceInterface
}

func NewEmailAuthHandler(
	logger *logrus.Logger,
	emailAuthService email_auth_service.EmailAuthServiceInterface,
	webhookService webhook_service.WebhookServiceInterface,
) *EmailAuthHandler {
	return &EmailAuthHandler{
		logger:           logger,
		emailAuthService: emailAuthService,
		webhookService:   webhookService,
	}
}

func RegisterEmailAuthRoute(route *gin.RouterGroup, handler *EmailAuthHandler) {
	route.POST("/invite", handler.EmailAuthInvitation)
	route.POST("/create", handler.EmailRegisterWithoutSendOTP)
	route.POST("/register", handler.EmailRegister)
	route.POST("/login", handler.EmailLogin)
	route.POST("/username-login", handler.UsernameLogin)
	route.POST("/resend", handler.EmailResendOTP)
	route.POST("/verify-otp", handler.ForgetPasswordVerify)
	route.POST("/verify-otp-username", handler.VerifyOTPWithUsername)
}

func RegisterSecureEmailAuthRoute(route *gin.RouterGroup, handler *EmailAuthHandler) {
	route.POST("/verify", handler.EmailVerify)
	route.POST("/verify-username", handler.EmailVerifyWithUsername)
	route.PUT("/password", handler.UpdatePassword)
	route.POST("/get-auth", handler.GetAuthForEmail)
}

func (h *EmailAuthHandler) EmailRegister(ctx *gin.Context) {
	var request servicemodel.EmailRegisterRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailRegister: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.emailAuthService.CreateEmailAuthAndOTP(ctx, request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailRegister: error creating auth for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	if !utils.IsEmptyString(config.Get().Webhooks.CreatedAuth) {
		err = h.webhookService.SendAuthWebhook(ctx, config.Get().Webhooks.CreatedAuth, auth)
		if err != nil {
			h.logger.WithContext(ctx).Errorf("EmailRegister: error sending webhook. Error: %v", err)
		}
	}

	response, err := responseutils.GenerateRegisteredEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailRegister: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) EmailRegisterWithoutSendOTP(ctx *gin.Context) {
	var request servicemodel.EmailRegisterRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailRegisterWithoutSendOTP: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.emailAuthService.CreateNewAuth(ctx, request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailRegisterWithoutSendOTP: error creating auth for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	if !utils.IsEmptyString(config.Get().Webhooks.CreatedAuth) {
		err = h.webhookService.SendAuthWebhook(ctx, config.Get().Webhooks.CreatedAuth, auth)
		if err != nil {
			h.logger.WithContext(ctx).Errorf("EmailRegisterWithoutSendOTP: error sending webhook. Error: %v", err)
		}
	}

	response, err := responseutils.GenerateRegisteredEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailRegisterWithoutSendOTP: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) EmailAuthInvitation(ctx *gin.Context) {
	var request servicemodel.EmailInviteRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailAuthInvitation: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.emailAuthService.CreateEmailAuthAndSendCred(ctx, request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailAuthInvitation: error creating auth for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	if !utils.IsEmptyString(config.Get().Webhooks.CreatedAuth) {
		err = h.webhookService.SendAuthWebhook(ctx, config.Get().Webhooks.CreatedAuth, auth)
		if err != nil {
			h.logger.WithContext(ctx).Errorf("EmailAuthInvitation: error sending webhook. Error: %v", err)
		}
	}

	response, err := responseutils.GenerateRegisteredEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailAuthInvitation: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) EmailVerify(ctx *gin.Context) {
	authCtx, ok := ctx.Get("auth")
	if !ok {
		h.logger.WithContext(ctx).Errorf("EmailVerify: error getting auth from context. Error: auth ctx not found")
		ctx.JSON(http.StatusUnauthorized, servicemodel.ErrorResponse{
			Message:   "unauthorized",
			ErrorCode: http.StatusUnauthorized,
		})
		return
	}
	auth := authCtx.(*models.Auth)

	var request servicemodel.EmailVerifyRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailVerify: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err = h.emailAuthService.VerifyEmailAuth(ctx, request.Code, auth.Email)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailVerify: error verifying auth for email %v. Error: %v", auth.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailVerify: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) EmailVerifyWithUsername(ctx *gin.Context) {
	authCtx, ok := ctx.Get("auth")
	if !ok {
		h.logger.WithContext(ctx).Errorf("EmailVerify: error getting auth from context. Error: auth ctx not found")
		ctx.JSON(http.StatusUnauthorized, servicemodel.ErrorResponse{
			Message:   "unauthorized",
			ErrorCode: http.StatusUnauthorized,
		})
		return
	}
	auth := authCtx.(*models.Auth)

	var request servicemodel.EmailVerifyRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailVerify: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err = h.emailAuthService.VerifyEmailUsernameAuth(ctx, request.Code, auth.Email, auth.EmailAuth.Username)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailVerify: error verifying auth for email %v. Error: %v", auth.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailVerify: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) ForgetPasswordVerify(ctx *gin.Context) {
	var request servicemodel.ForgetPasswordVerifyRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("ForgetPasswordVerify: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.emailAuthService.VerifyOTP(ctx, request.Code, request.Email)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("ForgetPasswordVerify: error verifying auth for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("ForgetPasswordVerify: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) VerifyOTPWithUsername(ctx *gin.Context) {
	var request servicemodel.VerifyOTPWithUsernameRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("VerifyOTPWithUsername: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.emailAuthService.VerifyOTPWithUsername(ctx, request.Code, request.Email, request.Username)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("VerifyOTPWithUsername: error verifying auth for email %v and "+
			"username %v. Error: %v", request.Email, request.Username, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("VerifyOTPWithUsername: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) EmailLogin(ctx *gin.Context) {
	var request servicemodel.EmailLoginRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailLogin: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.emailAuthService.VerifyEmailPassword(ctx, request.Email, request.Password)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailLogin: error verifying password for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailLogin: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) EmailResendOTP(ctx *gin.Context) {
	var request servicemodel.EmailResendOTPRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailResendOTP: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	err = h.emailAuthService.ResendOTP(ctx, request.Email)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("EmailResendOTP: error sending otp email for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, servicemodel.SuccessResponse{
		Message:     "OTP sent to your email",
		SuccessCode: http.StatusOK,
	})
}

func (h *EmailAuthHandler) UpdatePassword(ctx *gin.Context) {
	authCtx, ok := ctx.Get("auth")
	if !ok {
		h.logger.WithContext(ctx).Errorf("UpdatePassword: error getting auth from context. Error: auth ctx not found")
		ctx.JSON(http.StatusUnauthorized, servicemodel.ErrorResponse{
			Message:   "unauthorized",
			ErrorCode: http.StatusUnauthorized,
		})
		return
	}
	auth := authCtx.(*models.Auth)

	var request servicemodel.UpdatePasswordRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("UpdatePassword: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	err = h.emailAuthService.UpdatePassword(ctx, auth.EmailAuth, request.Password)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("UpdatePassword: error updating password for email %v. Error: %v", auth.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, servicemodel.SuccessResponse{
		Message:     "password updated",
		SuccessCode: http.StatusOK,
	})
}

func (h *EmailAuthHandler) UsernameLogin(ctx *gin.Context) {
	var request servicemodel.UsernameLoginRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("UsernameLogin: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
		return
	}

	auth, err := h.emailAuthService.VerifyUsernamePassword(ctx, request.Username, request.Password)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("UsernameLogin: error verifying password for username %v. Error: %v", request.Username, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("UsernameLogin: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

func (h *EmailAuthHandler) GetAuthForEmail(ctx *gin.Context) {
	var request servicemodel.GetAuthForEmailRequest
	err := ctx.Bind(&request)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("GetAuthForEmail: error binding request. Error: %v", err)
		ctx.JSON(http.StatusBadRequest, servicemodel.ErrorResponse{
			Message:   "bad request",
			ErrorCode: http.StatusBadRequest,
		})
	}

	auth, err := h.emailAuthService.GetAuthByEmail(ctx, request.Email)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("GetAuthForEmail: error getting auth for email %v. Error: %v", request.Email, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})

		return
	}

	response, err := responseutils.GenerateEmailAuthResponse(auth)
	if err != nil {
		h.logger.WithContext(ctx).Errorf("GetAuthForEmail: generating response for uid %v. Error: %v", auth.UID, err)
		ctx.JSON(http.StatusInternalServerError, servicemodel.ErrorResponse{
			Message:   err.Error(),
			ErrorCode: http.StatusInternalServerError,
		})

		return
	}

	ctx.JSON(http.StatusOK, response)
}
