package client

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entclient "github.com/mandacode-com/mandacode-idp/ent/appclient"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

// FindByClientID finds a client by client ID.
func (r *Repository) FindByClientID(ctx context.Context, clientID client.ClientID) (*client.Client, error) {
	e, err := r.client.AppClient.Query().
		Where(entclient.ClientID(clientID.String())).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
