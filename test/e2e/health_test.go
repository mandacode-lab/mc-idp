package e2e

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (s *E2ETestSuite) TestAuthHealthCheck() {
	resp, err := s.authClient.Get("/health").Do()
	require.NoError(s.T(), err)
	assert.Equal(s.T(), 200, resp.StatusCode)
}

func (s *E2ETestSuite) TestMgmtHealthCheck() {
	resp, err := s.mgmtClient.Get("/health").Do()
	require.NoError(s.T(), err)
	assert.Equal(s.T(), 200, resp.StatusCode)
}
