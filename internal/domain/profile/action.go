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
