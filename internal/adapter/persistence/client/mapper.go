package client

import (
	"errors"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// toDomain converts an ent.AppClient to a domain client.Client.
func toDomain(e *ent.AppClient) (*client.Client, error) {
	if e == nil {
		return nil, errors.New("client entity is nil")
	}

	audiences := make([]domain.Audience, len(e.Audiences))
	for i, a := range e.Audiences {
		aud, err := domain.NewAudience(a)
		if err != nil {
			return nil, err
		}
		audiences[i] = aud
	}

	clientID, err := client.NewClientID(e.ClientID)
	if err != nil {
		return nil, err
	}

	encryptedSecret, err := client.NewEncryptedSecret(e.EncryptedSecret)
	if err != nil {
		return nil, err
	}

	name, err := client.NewClientName(e.Name)
	if err != nil {
		return nil, err
	}

	poolID, err := pool.NewPoolInternalID(e.PoolID)
	if err != nil {
		return nil, err
	}

	internalID, err := client.NewClientInternalID(e.ID)
	if err != nil {
		return nil, err
	}

	return client.NewClient(
		internalID,
		clientID,
		encryptedSecret,
		name,
		audiences,
		poolID,
		e.CreatedAt,
		e.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.AppClient to domain clients.
func toDomainList(entities []*ent.AppClient) ([]*client.Client, error) {
	result := make([]*client.Client, len(entities))
	for i, e := range entities {
		client, err := toDomain(e)
		if err != nil {
			return nil, err
		}
		result[i] = client
	}
	return result, nil
}

// audiencesToStrings converts domain audiences to string slice.
func audiencesToStrings(audiences []domain.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = a.String()
	}
	return result
}
