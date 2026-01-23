package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// SetName updates the policy name.
func (p *TokenPolicy) SetName(name TokenPolicyName) {
	p.name = name
	p.updatedAt = time.Now()
}

// SetAudiences updates the policy audiences.
func (p *TokenPolicy) SetAudiences(audiences []Audience) {
	p.audiences = audiences
	p.updatedAt = time.Now()
}

// SetDuration updates the token duration.
func (p *TokenPolicy) SetDuration(duration time.Duration) {
	p.duration = duration
	p.updatedAt = time.Now()
}

// SetCurrentKeyID assigns a signing key to this policy.
func (p *TokenPolicy) SetCurrentKeyID(keyID signingkey.KeyID) {
	p.currentKeyID = keyID
	p.updatedAt = time.Now()
}


