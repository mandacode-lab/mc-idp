package token

import (
	"errors"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

func convertAlgorithmToMethod(alg signingkey.KeyAlgorithm) (jwt.SigningMethod, error) {
	switch alg {
	case signingkey.AlgorithmRS256:
		return jwt.SigningMethodRS256, nil
	case signingkey.AlgorithmRS384:
		return jwt.SigningMethodRS384, nil
	case signingkey.AlgorithmRS512:
		return jwt.SigningMethodRS512, nil
	default:
		return nil, errors.New("unsupported signing algorithm")
	}
}
