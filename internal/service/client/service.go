package client

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

var _ service.ClientService = (*Service)(nil)

type Service struct {
	clientRepo repo.ClientRepository
	encryptor  encrypt.Encryptor
	rand       rand.Generator
}

func NewService(
	clientRepo repo.ClientRepository,
	encryptor encrypt.Encryptor,
	rand rand.Generator,
) *Service {
	return &Service{
		clientRepo: clientRepo,
		encryptor:  encryptor,
		rand:       rand,
	}
}
