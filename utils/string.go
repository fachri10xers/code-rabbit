package utils

import (
	"encoding/base64"
	"fmt"
	"math/rand"
	"strings"
)

func IsEmptyString(s string) bool {
	return s == ""
}

func DecodeBase64(tokenString string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(tokenString)
}

func EncodeBase64(byteArr []byte) string {
	return base64.StdEncoding.EncodeToString(byteArr)
}

func GenerateShopifyCallbackRedirectUrl(host, apiKey string) string {
	shopifyAdminDomain, _ := DecodeBase64(AddPaddingToString(host))
	return fmt.Sprintf("https://%v/apps/%v", string(shopifyAdminDomain), apiKey)
}

func AddPaddingToString(str string) string {
	if len(str)%4 == 0 {
		return str
	}
	return str + strings.Repeat("=", 4-(len(str)%4))
}

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func RandStringBytesRmndr(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Int63()%int64(len(letterBytes))]
	}
	return string(b)
}
