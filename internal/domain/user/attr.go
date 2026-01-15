package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type UserAttribute struct {
	userID      UserID
	attributeID attr.AttributeID
	value       AttributeValue
	createdAt   time.Time
	updatedAt   time.Time
}

func NewUserAttribute(
	userID UserID,
	attributeID attr.AttributeID,
	value AttributeValue,
	createdAt time.Time,
	updatedAt time.Time,
) *UserAttribute {
	return &UserAttribute{
		userID:      userID,
		attributeID: attributeID,
		value:       value,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

// Getter methods
func (u *UserAttribute) UserID() UserID                { return u.userID }
func (u *UserAttribute) AttributeID() attr.AttributeID { return u.attributeID }
func (u *UserAttribute) Value() AttributeValue         { return u.value }
func (u *UserAttribute) CreatedAt() time.Time          { return u.createdAt }
func (u *UserAttribute) UpdatedAt() time.Time          { return u.updatedAt }
