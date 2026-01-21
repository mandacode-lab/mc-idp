package service

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ClientView struct {
	PoolID    pool.PoolID
	Name      client.ClientName
	ClientID  client.ClientID
	Audiences []domain.Audience
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateClientCmd struct {
	PoolID    pool.PoolID
	Name      client.ClientName
	Audiences []domain.Audience
}

type CreateClientResult struct {
	ClientView
	RawSecret []byte
}

type GetClientCmd struct {
	ClientID client.ClientID
}

type GetClientResult struct {
	ClientView
}

type UpdateClientCmd struct {
	ID        client.InternalID
	Name      *client.ClientName
	Audiences *[]domain.Audience
}

type RotateClientSecretCmd struct {
	ClientID client.ClientID
}

type RotateClientSecretResult struct {
	RawSecret []byte
}

type DeleteClientCmd struct {
	ClientID client.ClientID
}

type ListClientsCmd struct {
	PoolID       *pool.PoolID
	NameContains *string
	Limit        int
	Offset       int
}

type ListClientsResult struct {
	Clients []ClientView
	Total   int
}

type ClientService interface {
	CreateClient(ctx context.Context, input CreateClientCmd) (*CreateClientResult, error)
	GetClient(ctx context.Context, input GetClientCmd) (*GetClientResult, error)
	UpdateClient(ctx context.Context, input UpdateClientCmd) error
	RotateClientSecret(ctx context.Context, input RotateClientSecretCmd) (*RotateClientSecretResult, error)
	DeleteClient(ctx context.Context, input DeleteClientCmd) error
	ListClients(ctx context.Context, input ListClientsCmd) (*ListClientsResult, error)
}
