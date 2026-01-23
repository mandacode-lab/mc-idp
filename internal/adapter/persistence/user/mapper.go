package user

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// toDomain converts an ent.User to a domain user.User.
func toDomain(e *ent.User) *user.User {
	if e == nil {
		return nil
	}

	roles := make([]user.Role, len(e.Roles))
	for i, r := range e.Roles {
		roles[i] = user.Role(r)
	}

	attributes := make(map[attr.AttributeInternalID]user.UserAttribute)
	if e.Edges.Attributes != nil {
		for _, a := range e.Edges.Attributes {
			attributes[attr.AttributeInternalID(a.AttributeID)] = user.NewUserAttribute(
				attr.AttributeInternalID(a.AttributeID),
				user.AttributeValue(a.Value),
				a.CreatedAt,
				a.UpdatedAt,
			)
		}
	}

	return user.NewUser(
		user.UserInternalID(e.ID),
		user.Subject(e.Subject),
		pool.PoolInternalID(e.PoolID),
		roles,
		attributes,
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.User to domain users.
func toDomainList(entities []*ent.User) []*user.User {
	result := make([]*user.User, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}

// rolesToStrings converts domain roles to string slice.
func rolesToStrings(roles []user.Role) []string {
	result := make([]string, len(roles))
	for i, r := range roles {
		result[i] = string(r)
	}
	return result
}
