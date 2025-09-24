package encryption

import (
	"fmt"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/golang-jwt/jwt/v4"
)

func VerifyToken(tokenString string) (jwt.MapClaims, *string, error) {
	credentials := config.Get().ShopifyConfig.Credentials
	var errResult error
	for _, credential := range credentials {
		tokens, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(credential.ApiSecret), nil
		})
		if err != nil {
			errResult = err
			fmt.Printf("VerifyToken: Error verifying token with api secret %v. Error: %v\n", credential.ApiSecret, err)
			continue
		} else {
			fmt.Printf("VerifyToken: Token verified using api secret %v. API Key: %v. Error: %v\n", credential.ApiSecret,
				credential.ApiKey, err)

			if claims, ok := tokens.Claims.(jwt.MapClaims); ok && tokens.Valid {
				return claims, &credential.ApiKey, nil
			}
		}
	}
	return nil, nil, errResult
}
