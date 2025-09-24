package shopify_auth_service

import (
	goshopify "github.com/bold-commerce/go-shopify/v3"
	"github.com/fachri10xers/code-rabbit/config"
)

func NewShopifyApp(
	shopifyConfig config.ShopifyConfig,
) *goshopify.App {
	return &goshopify.App{
		ApiKey:      shopifyConfig.Credentials[0].ApiKey,
		ApiSecret:   shopifyConfig.Credentials[0].ApiSecret,
		RedirectUrl: shopifyConfig.AuthCallbackURL,
		Scope:       shopifyConfig.Scope,
	}
}
