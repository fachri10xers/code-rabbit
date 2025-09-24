package main

import (
	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/datalayer"
	"github.com/fachri10xers/code-rabbit/datalayer/actions"
	"github.com/fachri10xers/code-rabbit/handlers"
	"github.com/fachri10xers/code-rabbit/middleware"
	auth_service "github.com/fachri10xers/code-rabbit/services/auth"
	email_service "github.com/fachri10xers/code-rabbit/services/email"
	email_auth_service "github.com/fachri10xers/code-rabbit/services/email_auth"
	firebase_auth_service "github.com/fachri10xers/code-rabbit/services/firebase_auth"
	shopify_auth_service "github.com/fachri10xers/code-rabbit/services/shopify_auth"
	webhook_service "github.com/fachri10xers/code-rabbit/services/webhook"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func main() {
	logger := logrus.New()
	config.Load("./")

	if config.Get().Platform.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	datalayer.InitDB(logger)
	db := datalayer.GetDB()

	postmarkConfig := config.Get().Postmark

	postmarkClient := email_service.NewPostmarkClient(postmarkConfig.ServerToken, postmarkConfig.AccountToken)
	firebaseClient := firebase_auth_service.NewFirebaseClient(config.Get().FirebaseConfig.CredentialPath)
	shopifyApp := shopify_auth_service.NewShopifyApp(config.Get().ShopifyConfig)

	authAction := actions.NewAuthAction(db)
	emailAuthAction := actions.NewEmailAuthAction(db)
	otpAction := actions.NewOTPAction(db)
	firebaseAuthAction := actions.NewFirebaseAuthAction(db)
	shopifyAuthAction := actions.NewShopifyAuthAction(db)
	webhookLogAction := actions.NewWebhookLogAction(db)

	emailService := email_service.NewEmailService(logger, postmarkClient)
	webhookService := webhook_service.NewWebhookService(logger, webhookLogAction)
	authService := auth_service.NewAuthService(logger, authAction)
	emailAuthService := email_auth_service.NewEmailAuthService(logger, authAction, emailAuthAction, otpAction, emailService)
	firebaseAuthService := firebase_auth_service.NewFirebaseAuthService(logger, firebaseClient, firebaseAuthAction, authAction)
	shopifyAuthService := shopify_auth_service.NewShopifyAuthService(logger, shopifyApp, authAction, shopifyAuthAction)

	authHandler := handlers.NewAuthHandler(logger, authService)
	emailAuthHandler := handlers.NewEmailAuthHandler(logger, emailAuthService, webhookService)
	firebaseAuthHandler := handlers.NewFirebaseAuthHandler(logger, firebaseAuthService, webhookService)
	shopifyAuthHandler := handlers.NewShopifyAuthHandler(logger, shopifyAuthService, webhookService)

	authMiddleware := middleware.NewAuthMiddleware(logger, authService)

	router := gin.Default()
	router.Use(middleware.CORS())

	router.GET("/ping", handlers.HealthCheckHandler{}.Index)

	handlers.RegisterAuthRoute(router.Group("/auth"), authHandler)
	handlers.RegisterEmailAuthRoute(router.Group("/email"), emailAuthHandler)
	handlers.RegisterFirebaseAuthRoute(router.Group("/firebase"), firebaseAuthHandler)
	handlers.RegisterShopifyAuthRoute(router.Group("/shopify"), shopifyAuthHandler)

	router.Use(authMiddleware.VerifyAuthToken)
	handlers.RegisterSecureAuthRoute(router.Group("/auth"), authHandler)
	handlers.RegisterSecureEmailAuthRoute(router.Group("/email"), emailAuthHandler)

	if config.Get().Platform.Port == "" {
		router.Run()
	} else {
		router.Run(config.Get().Platform.Port)
	}
}
