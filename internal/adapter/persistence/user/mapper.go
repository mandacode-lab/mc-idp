package user

import (
	"fmt"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/domain/user"
)

func toDomain(u *ent.User) (*user.User, error) {
	if u == nil {
		return nil, fmt.Errorf("user entity is nil")
	}

	var id *user.UserInternalID
	if u.ID != 0 {
		internalID, err := user.NewUserInternalID(u.ID)
		if err != nil {
			return nil, fmt.Errorf("invalid user id: %w", err)
		}
		id = &internalID
	}

	subject, err := user.NewSubject(u.Subject)
	if err != nil {
		return nil, fmt.Errorf("invalid subject: %w", err)
	}

	poolID, err := pool.NewPoolInternalID(u.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool_id: %w", err)
	}

	providers := make(map[provider.ProviderInternalID]*user.UserProvider)
	if u.Edges.Providers != nil {
		for _, up := range u.Edges.Providers {
			providerInternalID, err := provider.NewProviderInternalID(up.ProviderID)
			if err != nil {
				return nil, fmt.Errorf("invalid provider id: %w", err)
			}

			providerUID, err := user.NewProviderUID(up.ProviderUID)
			if err != nil {
				return nil, fmt.Errorf("invalid provider uid: %w", err)
			}

			providers[providerInternalID] = user.NewUserProvider(
				providerInternalID,
				providerUID,
				up.CreatedAt,
			)
		}
	}

	return user.NewUser(
		id,
		subject,
		poolID,
		providers,
		u.CreatedAt,
		u.UpdatedAt,
	), nil
}

func toDomainList(users []*ent.User) ([]*user.User, error) {
	result := make([]*user.User, 0, len(users))
	for _, u := range users {
		domain, err := toDomain(u)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, nil
}

func poolToDomain(p *ent.Pool) (*pool.Pool, error) {
	if p == nil {
		return nil, fmt.Errorf("pool entity is nil")
	}

	internalID, err := pool.NewPoolInternalID(p.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool id: %w", err)
	}

	poolID, err := pool.NewPoolID(p.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool_id: %w", err)
	}

	name, err := pool.NewPoolName(p.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid pool name: %w", err)
	}

	var description pool.PoolDescription
	if p.Description != "" {
		description, err = pool.NewPoolDescription(p.Description)
		if err != nil {
			return nil, fmt.Errorf("invalid pool description: %w", err)
		}
	}

	var issuer pool.Issuer
	if p.Issuer != "" {
		issuer, err = pool.NewIssuer(p.Issuer)
		if err != nil {
			return nil, fmt.Errorf("invalid pool issuer: %w", err)
		}
	}

	return pool.NewPool(
		&internalID,
		poolID,
		name,
		description,
		issuer,
		p.CreatedAt,
		p.UpdatedAt,
	), nil
}
