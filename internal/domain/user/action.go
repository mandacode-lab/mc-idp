package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

func (u *User) SetAttribute(attributeID attr.AttributeInternalID, value AttributeValue) {
	now := time.Now()
	attr := NewUserAttribute(attributeID, value, now, now)
	u.attributes[attributeID] = attr
	u.updatedAt = now
}

func (u *User) RemoveAttribute(attributeID attr.AttributeInternalID) {
	delete(u.attributes, attributeID)
	u.updatedAt = time.Now()
}

func (u *User) GetAttribute(attributeID attr.AttributeInternalID) *UserAttribute {
	if attr, exists := u.attributes[attributeID]; exists {
		return &attr
	}
	return nil
}

func (u *User) GetAttributes() map[attr.AttributeInternalID]UserAttribute {
	return u.attributes
}
