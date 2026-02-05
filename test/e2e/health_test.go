package e2e

func (s *E2ETestSuite) TestHealthCheck() {
	s.Run("Auth server health", func() {
		resp, err := s.authClient.Get(HealthPath).Do()
		s.Require().NoError(err)
		s.Assert().Equal(200, resp.StatusCode)
	})

	s.Run("Mgmt server health", func() {
		resp, err := s.mgmtClient.Get(HealthPath).Do()
		s.Require().NoError(err)
		s.Assert().Equal(200, resp.StatusCode)
	})
}
