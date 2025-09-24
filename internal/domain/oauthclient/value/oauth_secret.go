package value

import "errors"

var ErrInvalidOAuthSecret = errors.New("invalid oauth secret")

type OAuthSecret struct {
	ciphertext []byte
	nonce      []byte
}

func NewOAuthSecret(ciphertext, nonce []byte) (OAuthSecret, error) {
	if len(ciphertext) == 0 || len(nonce) == 0 {
		return OAuthSecret{}, ErrInvalidOAuthSecret
	}
	return OAuthSecret{
		ciphertext: ciphertext,
		nonce:      nonce,
	}, nil
}

func (os OAuthSecret) Ciphertext() []byte {
	return os.ciphertext
}

func (os OAuthSecret) Nonce() []byte {
	return os.nonce
}
