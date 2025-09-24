package encryption

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"log"
	"strings"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/fachri10xers/code-rabbit/utils"
)

func Decrypt(ctx context.Context, key []byte, b64 string) (string, error) {
	text, _ := utils.DecodeBase64(b64)
	block, err := aes.NewCipher(key)
	if err != nil {
		log.Printf("Decrypt: unable to create new cipher, error : %v", err)
		return "", fmt.Errorf("unable to create new cipher, error : %v", err)
	}
	if len(text) < aes.BlockSize {
		log.Printf("Decrypt: invalid string to decrypt")
		return "", fmt.Errorf("invalid string to decrypt")
	}
	iv := text[:aes.BlockSize]
	text = text[aes.BlockSize:]
	cfb := cipher.NewCFBDecrypter(block, iv)
	cfb.XORKeyStream(text, text)
	return string(text), nil
}

func DecryptToken(ctx context.Context, token string) ([]string, error) {
	key := []byte(config.Get().Auth.SecretKey)
	decryptedAuthToken, err := Decrypt(ctx, key, token)
	if err != nil {
		return nil, fmt.Errorf("unable to decrypt token. Error %v", err)
	}
	return strings.Split(decryptedAuthToken, config.Delimiter), nil
}
