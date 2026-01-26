package profile

import (
	"time"
)

// UpdateUsername updates the username.
func (p *Profile) UpdateUsername(username Username) {
	p.username = username
	p.updatedAt = time.Now()
}

// UpdateEmail updates the email.
func (p *Profile) UpdateEmail(email *Email) {
	p.email = email
	p.updatedAt = time.Now()
}

// UpdateEmailVerified updates the email verification status.
func (p *Profile) UpdateEmailVerified(verified bool) {
	p.emailVerified = verified
	p.updatedAt = time.Now()
}

// UpdateNickname updates the nickname.
func (p *Profile) UpdateNickname(nickname *Nickname) {
	p.nickname = nickname
	p.updatedAt = time.Now()
}

// UpdateFullName updates the full name.
func (p *Profile) UpdateFullName(fullName *FullName) {
	p.fullName = fullName
	p.updatedAt = time.Now()
}

// UpdateBio updates the bio.
func (p *Profile) UpdateBio(bio *Bio) {
	p.bio = bio
	p.updatedAt = time.Now()
}

// UpdateAvatarURL updates the avatar URL.
func (p *Profile) UpdateAvatarURL(avatarURL *AvatarURL) {
	p.avatarURL = avatarURL
	p.updatedAt = time.Now()
}

// SetCustomAttribute sets or updates a custom attribute.
func (p *Profile) SetCustomAttribute(key CustomAttributeKey, value CustomAttributeValue) {
	if p.customAttrs == nil {
		p.customAttrs = make(map[CustomAttributeKey]CustomAttributeValue)
	}
	p.customAttrs[key] = value
	p.updatedAt = time.Now()
}

// RemoveCustomAttribute removes a custom attribute.
func (p *Profile) RemoveCustomAttribute(key CustomAttributeKey) {
	if p.customAttrs != nil {
		delete(p.customAttrs, key)
		p.updatedAt = time.Now()
	}
}

// GetCustomAttribute retrieves a custom attribute value.
func (p *Profile) GetCustomAttribute(key CustomAttributeKey) *CustomAttributeValue {
	if p.customAttrs == nil {
		return nil
	}
	if value, exists := p.customAttrs[key]; exists {
		return &value
	}
	return nil
}

// HasCustomAttribute checks if a custom attribute exists.
func (p *Profile) HasCustomAttribute(key CustomAttributeKey) bool {
	if p.customAttrs == nil {
		return false
	}
	_, exists := p.customAttrs[key]
	return exists
}
