package auth

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (s *AuthTestSuite) TestHealthCheck() {
	resp, err := s.httpClient.Get("/health", nil)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), 200, resp.StatusCode)
}
