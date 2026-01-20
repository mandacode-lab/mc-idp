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

func (ua *UserAttribute) UserID() UserID                { return ua.userID }
func (ua *UserAttribute) AttributeID() attr.AttributeID { return ua.attributeID }
func (ua *UserAttribute) Value() AttributeValue         { return ua.value }
func (ua *UserAttribute) CreatedAt() time.Time          { return ua.createdAt }
func (ua *UserAttribute) UpdatedAt() time.Time          { return ua.updatedAt }
