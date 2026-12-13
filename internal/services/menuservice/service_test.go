package menuservice

import (
	"context"
	"testing"

	"coffee/internal/services/menuservice/mocks"

	"github.com/stretchr/testify/suite"
)

type MenuServiceSuite struct {
	suite.Suite
	ctx     context.Context
	storage *mocks.Storage
	cache   *mocks.Cache
	service *Service
}

func (s *MenuServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewStorage(s.T())
	s.cache = mocks.NewCache(s.T())
	s.service = New(s.storage, s.cache)
}

func TestMenuServiceSuite(t *testing.T) {
	suite.Run(t, new(MenuServiceSuite))
}
