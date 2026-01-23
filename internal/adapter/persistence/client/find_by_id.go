package client

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entclient "github.com/mandacode-com/mandacode-idp/ent/appclient"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

// FindByID finds a client by internal ID.
func (r *Repository) FindByID(ctx context.Context, id client.ClientInternalID) (*client.Client, error) {
	e, err := r.client.AppClient.Query().
		Where(entclient.ID(id.String())).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
