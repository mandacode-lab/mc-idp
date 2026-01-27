package poolprovider

import (
	"errors"
	"slices"
	"time"
)

type ClaimDefinition struct {
	claimKey    ClaimKey
	claimTarget ClaimTarget
	claimFormat *ClaimFormat
	required    bool
	createdAt   time.Time
	updatedAt   time.Time
}

func NewClaimDefinition(
	claimKey ClaimKey,
	claimTarget ClaimTarget,
	claimFormat *ClaimFormat,
	createdAt time.Time,
	updatedAt time.Time,
) *ClaimDefinition {
	if claimTarget != ClaimTargetCustom {
		claimFormat = nil
	}
	return &ClaimDefinition{
		claimKey:    claimKey,
		claimTarget: claimTarget,
		claimFormat: claimFormat,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

// Getters
func (c *ClaimDefinition) ClaimKey() ClaimKey        { return c.claimKey }
func (c *ClaimDefinition) ClaimTarget() ClaimTarget  { return c.claimTarget }
func (c *ClaimDefinition) ClaimFormat() *ClaimFormat { return c.claimFormat }
func (c *ClaimDefinition) Required() bool            { return c.required }
func (c *ClaimDefinition) CreatedAt() time.Time      { return c.createdAt }
func (c *ClaimDefinition) UpdatedAt() time.Time      { return c.updatedAt }

// Value Objects
type ClaimKey string

func (c ClaimKey) String() string {
	return string(c)
}

func NewClaimKey(value string) (ClaimKey, error) {
	if value == "" {
		return "", errors.New("claim key cannot be empty")
	}
	return ClaimKey(value), nil
}

type ClaimTarget string

const (
	ClaimTargetUsername      ClaimTarget = "USERNAME"
	ClaimTargetEmail         ClaimTarget = "EMAIL"
	ClaimTargetEmailVerified ClaimTarget = "EMAIL_VERIFIED"
	ClaimTargetNickname      ClaimTarget = "NICKNAME"
	ClaimTargetFullName      ClaimTarget = "FULL_NAME"
	ClaimTargetBio           ClaimTarget = "BIO"
	ClaimTargetAvatarURL     ClaimTarget = "AVATAR_URL"
	ClaimTargetCustom        ClaimTarget = "CUSTOM"
)

func (c ClaimTarget) String() string {
	return string(c)
}

func (c ClaimTarget) Values() []string {
	return []string{
		string(ClaimTargetUsername),
		string(ClaimTargetEmail),
		string(ClaimTargetEmailVerified),
		string(ClaimTargetNickname),
		string(ClaimTargetFullName),
		string(ClaimTargetBio),
		string(ClaimTargetAvatarURL),
		string(ClaimTargetCustom),
	}
}

func NewClaimTarget(value string) (ClaimTarget, error) {
	if value == "" {
		return "", errors.New("claim target cannot be empty")
	}
	claimTarget := ClaimTarget(value)
	if slices.Contains(claimTarget.Values(), value) {
		return claimTarget, nil
	}
	return "", errors.New("invalid claim target: " + value)
}

type ClaimFormat string

const (
	ClaimFormatString  ClaimFormat = "STRING"
	ClaimFormatBool    ClaimFormat = "BOOL"
	ClaimFormatInteger ClaimFormat = "INTEGER"
)

func (c ClaimFormat) String() string {
	return string(c)
}

func (c ClaimFormat) Values() []string {
	return []string{
		string(ClaimFormatString),
		string(ClaimFormatBool),
		string(ClaimFormatInteger),
	}
}

func NewClaimFormat(value string) (ClaimFormat, error) {
	if value == "" {
		return "", errors.New("claim format cannot be empty")
	}
	claimFormat := ClaimFormat(value)
	if slices.Contains(claimFormat.Values(), value) {
		return claimFormat, nil
	}
	return "", errors.New("invalid claim format: " + value)
}
