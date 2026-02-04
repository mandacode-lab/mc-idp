package provider

import (
	"context"
	"time"

	"github.com/mandacode-lab/mc-idp/ent"
	entprovider "github.com/mandacode-lab/mc-idp/ent/provider"
	"github.com/mandacode-lab/mc-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	repo "github.com/mandacode-lab/mc-idp/internal/port/repo"
)

// Create implements [repo.ProviderRepository].
func (r *providerRepository) Create(ctx context.Context, p *provider.Provider) (*provider.Provider, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	created, err := r.create(ctx, tx, p)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return toDomain(created)
}

// CreateTx implements [repo.ProviderRepository].
func (r *providerRepository) CreateTx(ctx context.Context, repoTx repo.Tx, p *provider.Provider) (*provider.Provider, error) {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, p)
	}

	created, err := r.create(ctx, entTx, p)
	if err != nil {
		return nil, err
	}

	return toDomain(created)
}

// create handles the actual creation logic within a transaction
func (r *providerRepository) create(ctx context.Context, tx *ent.Tx, p *provider.Provider) (*ent.Provider, error) {
	now := time.Now()

	providerBuilder := tx.Provider.Create().
		SetProviderID(p.ProviderID().String()).
		SetName(p.Name().String()).
		SetProviderType(p.Provider()).
		SetEnabled(p.Enabled()).
		SetCreatedAt(now).
		SetUpdatedAt(now)

	created, err := providerBuilder.Save(ctx)
	if err != nil {
		return nil, err
	}

	// Create OIDC provider if present
	if p.OIDC() != nil {
		oidcBuilder := tx.OIDCProvider.Create().
			SetProvider(created).
			SetIssuerURL(p.OIDC().IssuerURL().String()).
			SetClientID(p.OIDC().ClientID().String()).
			SetEncryptedClientSecret(p.OIDC().ClientSecret().Bytes()).
			SetRedirectURI(p.OIDC().RedirectURI().String()).
			SetScopes(scopeToStringList(p.OIDC().Scopes()))

		if _, err := oidcBuilder.Save(ctx); err != nil {
			return nil, err
		}
	}

	// Reload to get edges
	created, err = tx.Provider.Query().
		Where(entprovider.IDEQ(created.ID)).
		WithOidc(func(q *ent.OIDCProviderQuery) {
			q.WithProvider()
		}).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func scopeToStringList(scopes []provider.Scope) []string {
	result := make([]string, len(scopes))
	for i, s := range scopes {
		result[i] = s.String()
	}
	return result
}
