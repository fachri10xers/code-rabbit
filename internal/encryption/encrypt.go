package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	crand "crypto/rand"
	"fmt"
	"io"
	"log"

	"github.com/fachri10xers/code-rabbit/utils"
)

func Encrypt(key, text []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		log.Printf("Encrypt: invalid key passed to encrypt data. Error: %v", err)
		return "", fmt.Errorf("invalid key passed to encrypt data. Error: %v", err)
	}
	ciphertext := make([]byte, aes.BlockSize+len(text))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(crand.Reader, iv); err != nil {
		log.Printf("Encrypt: error while encrypting.Error: %v", err)
		return "", fmt.Errorf("error while encrypting. Error: %v", err)
	}
	cfb := cipher.NewCFBEncrypter(block, iv)
	cfb.XORKeyStream(ciphertext[aes.BlockSize:], text)
	return utils.EncodeBase64(ciphertext), nil
}
