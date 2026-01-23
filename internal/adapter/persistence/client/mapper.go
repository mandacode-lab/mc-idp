package client

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// toDomain converts an ent.AppClient to a domain client.Client.
func toDomain(e *ent.AppClient) *client.Client {
	if e == nil {
		return nil
	}

	audiences := make([]domain.Audience, len(e.Audiences))
	for i, a := range e.Audiences {
		audiences[i] = domain.Audience(a)
	}

	return client.NewClient(
		client.ClientInternalID(e.ID),
		client.ClientID(e.ClientID),
		client.EncryptedSecret(e.EncryptedSecret),
		client.ClientName(e.Name),
		audiences,
		pool.PoolInternalID(e.PoolID),
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.AppClient to domain clients.
func toDomainList(entities []*ent.AppClient) []*client.Client {
	result := make([]*client.Client, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}

// audiencesToStrings converts domain audiences to string slice.
func audiencesToStrings(audiences []domain.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = string(a)
	}
	return result
}
