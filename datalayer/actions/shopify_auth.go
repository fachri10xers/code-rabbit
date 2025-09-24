package actions

import (
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"gorm.io/gorm"
)

type ShopifyAuthActionInterface interface {
	FetchShopifyAuthByShopName(shopName string) (*models.ShopifyAuth, error)
}

type ShopifyAuthAction struct {
	db *gorm.DB
}

func NewShopifyAuthAction(db *gorm.DB) ShopifyAuthActionInterface {
	return &ShopifyAuthAction{db: db}
}

func (a *ShopifyAuthAction) FetchShopifyAuthByShopName(shopName string) (*models.ShopifyAuth, error) {
	var shopifyAuth models.ShopifyAuth
	err := a.db.Where("my_shopify_domain = ?", shopName).First(&shopifyAuth).Error
	return &shopifyAuth, err
}
