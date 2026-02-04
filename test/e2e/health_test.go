package e2e

func (s *E2ETestSuite) TestAuthHealthCheck() {
	resp, err := s.authClient.Get("/health").Do()
	s.Require().NoError(err)
	s.Assert().Equal(200, resp.StatusCode)
}

func (s *E2ETestSuite) TestMgmtHealthCheck() {
	resp, err := s.mgmtClient.Get("/health").Do()
	s.Require().NoError(err)
	s.Assert().Equal(200, resp.StatusCode)
}
