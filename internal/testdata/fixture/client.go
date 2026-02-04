package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
)

var (
	DefaultTestClientInternalID client.ClientInternalID
	DefaultTestClientID         client.ClientID
	DefaultTestClientName       client.ClientName
	DefaultTestClientSecret     client.EncryptedSecret
	DefaultTestClientAudiences  []client.Audience
)

func init() {
	var err error
	DefaultTestClientInternalID, err = client.NewClientInternalID(1)
	if err != nil {
		panic(err)
	}
	DefaultTestClientID, err = client.NewClientID("test-client-id-123")
	if err != nil {
		panic(err)
	}
	DefaultTestClientName, err = client.NewClientName("test-client")
	if err != nil {
		panic(err)
	}
	DefaultTestClientSecret, err = client.NewEncryptedSecret([]byte("encrypted-secret"))
	if err != nil {
		panic(err)
	}
	audience1, _ := client.NewAudience("https://test.app1.com")
	audience2, _ := client.NewAudience("https://test.app2.com")
	DefaultTestClientAudiences = []client.Audience{audience1, audience2}
}

type ClientOption func(*clientBuilder)

type clientBuilder struct {
	id        *client.ClientInternalID
	clientID  client.ClientID
	secret    client.EncryptedSecret
	name      client.ClientName
	audiences []client.Audience
	poolID    pool.PoolInternalID
	createdAt time.Time
	updatedAt time.Time
}

func Client(opts ...ClientOption) *client.Client {
	builder := &clientBuilder{
		id:        &DefaultTestClientInternalID,
		clientID:  DefaultTestClientID,
		secret:    DefaultTestClientSecret,
		name:      DefaultTestClientName,
		audiences: DefaultTestClientAudiences,
		poolID:    DefaultTestPoolInternalID,
		createdAt: fixedTime,
		updatedAt: fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return client.NewClient(
		builder.id,
		builder.clientID,
		builder.secret,
		builder.name,
		builder.audiences,
		builder.poolID,
		builder.createdAt,
		builder.updatedAt,
	)
}

// Client Options

func WithClientInternalID(id client.ClientInternalID) ClientOption {
	return func(b *clientBuilder) {
		b.id = &id
	}
}

func WithNoClientInternalID() ClientOption {
	return func(b *clientBuilder) {
		b.id = nil
	}
}

func WithClientID(clientID client.ClientID) ClientOption {
	return func(b *clientBuilder) {
		b.clientID = clientID
	}
}

func WithClientSecret(secret client.EncryptedSecret) ClientOption {
	return func(b *clientBuilder) {
		b.secret = secret
	}
}

func WithClientName(name client.ClientName) ClientOption {
	return func(b *clientBuilder) {
		b.name = name
	}
}

func WithClientAudiences(audiences []client.Audience) ClientOption {
	return func(b *clientBuilder) {
		b.audiences = audiences
	}
}

func WithClientPoolID(poolID pool.PoolInternalID) ClientOption {
	return func(b *clientBuilder) {
		b.poolID = poolID
	}
}

func WithClientCreatedAt(createdAt time.Time) ClientOption {
	return func(b *clientBuilder) {
		b.createdAt = createdAt
	}
}

func WithClientUpdatedAt(updatedAt time.Time) ClientOption {
	return func(b *clientBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithClientTimestamps(createdAt, updatedAt time.Time) ClientOption {
	return func(b *clientBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}
