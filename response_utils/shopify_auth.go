package responseutils

import (
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	servicemodel "github.com/fachri10xers/code-rabbit/service_model"
	"github.com/jinzhu/copier"
)

func GenerateShopifyAuthResponse(shopifyAuth *models.ShopifyAuth) (servicemodel.ShopifyAuthResponse, error) {
	var response servicemodel.ShopifyAuthResponse
	err := copier.Copy(&response, shopifyAuth)
	if err != nil {
		return response, err
	}

	return response, nil
}
