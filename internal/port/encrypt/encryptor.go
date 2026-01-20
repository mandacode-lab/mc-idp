package encrypt

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain"
)

type Encryptor interface {
	Encrypt(plainText *domain.SecureBytes) ([]byte, error)
	Decrypt(cipherText []byte) (*domain.SecureBytes, error)
}
