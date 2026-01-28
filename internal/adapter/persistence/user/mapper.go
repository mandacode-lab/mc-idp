package user

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

func toDomain(u *ent.User) *user.User {
	var id *user.UserInternalID
	if u.ID != 0 {
		id = new(user.UserInternalID)
		*id = user.UserInternalID(u.ID)
	}

	subject, _ := user.NewSubject(u.Subject)
	poolID := pool.PoolInternalID(u.Edges.Pool.ID)

	providers := make(map[provider.ProviderInternalID]*user.UserProvider)
	if u.Edges.Providers != nil {
		for _, up := range u.Edges.Providers {
			providerUID, _ := user.NewProviderUID(up.ProviderUID)
			providers[provider.ProviderInternalID(up.ProviderID)] = user.NewUserProvider(
				provider.ProviderInternalID(up.ProviderID),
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
	)
}

func toDomainList(users []*ent.User) []*user.User {
	result := make([]*user.User, len(users))
	for i, u := range users {
		result[i] = toDomain(u)
	}
	return result
}

func poolToDomain(p *ent.Pool) *pool.Pool {
	if p == nil {
		return nil
	}

	internalID, _ := pool.NewPoolInternalID(p.ID)
	poolID := pool.PoolID(p.PoolID)
	name := pool.PoolName(p.Name)
	description := pool.PoolDescription(p.Description)
	issuer := pool.Issuer(p.Issuer)

	return pool.NewPool(
		&internalID,
		poolID,
		name,
		description,
		issuer,
		p.CreatedAt,
		p.UpdatedAt,
	)
}
