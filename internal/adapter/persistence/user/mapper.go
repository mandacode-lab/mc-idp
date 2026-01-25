package user

import (
	"errors"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// toDomain converts an ent.User to a domain user.User.
func toDomain(e *ent.User) (*user.User, error) {
	if e == nil {
		return nil, errors.New("user entity is nil")
	}

	roles := make([]user.Role, len(e.Roles))
	for i, r := range e.Roles {
		role, err := user.NewRole(r)
		if err != nil {
			return nil, err
		}
		roles[i] = role
	}

	attributes := make(map[attr.AttributeInternalID]user.UserAttribute)
	if e.Edges.Attributes != nil {
		for _, a := range e.Edges.Attributes {
			attrID, err := attr.NewAttributeInternalID(a.AttributeID)
			if err != nil {
				return nil, err
			}
			attrValue, err := user.NewAttributeValue(a.Value)
			if err != nil {
				return nil, err
			}
			attributes[attrID] = user.NewUserAttribute(
				attrID,
				attrValue,
				a.CreatedAt,
				a.UpdatedAt,
			)
		}
	}

	internalID, err := user.NewUserInternalID(e.ID)
	if err != nil {
		return nil, err
	}

	subject, err := user.NewSubject(e.Subject)
	if err != nil {
		return nil, err
	}

	poolID, err := pool.NewPoolInternalID(e.PoolID)
	if err != nil {
		return nil, err
	}

	return user.NewUser(
		internalID,
		subject,
		poolID,
		roles,
		attributes,
		e.CreatedAt,
		e.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.User to domain users.
func toDomainList(entities []*ent.User) ([]*user.User, error) {
	result := make([]*user.User, len(entities))
	for i, e := range entities {
		u, err := toDomain(e)
		if err != nil {
			return nil, err
		}
		result[i] = u
	}
	return result, nil
}

// rolesToStrings converts domain roles to string slice.
func rolesToStrings(roles []user.Role) []string {
	result := make([]string, len(roles))
	for i, r := range roles {
		result[i] = r.String()
	}
	return result
}
