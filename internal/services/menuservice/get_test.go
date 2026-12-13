package menuservice

import (
	"errors"

	"coffee/internal/models"
)

func (s *MenuServiceSuite) TestListFromCache() {
	items := []models.MenuItem{{ID: 1, Name: "Чай"}}
	s.cache.EXPECT().Get(s.ctx).Return(items, nil).Once()

	actual, err := s.service.List(s.ctx)
	s.Require().NoError(err)
	s.Equal(items, actual)
}

func (s *MenuServiceSuite) TestListFromDatabase() {
	items := []models.MenuItem{{ID: 1, Name: "Чай"}}
	s.cache.EXPECT().Get(s.ctx).Return(nil, errors.New("cache miss")).Once()
	s.storage.EXPECT().ListMenu(s.ctx).Return(items, nil).Once()
	s.cache.EXPECT().Set(s.ctx, items).Return(nil).Once()

	actual, err := s.service.List(s.ctx)
	s.Require().NoError(err)
	s.Equal(items, actual)
}

func (s *MenuServiceSuite) TestListWithoutRedis() {
	items := []models.MenuItem{{ID: 1, Name: "Чай"}}
	redisErr := errors.New("redis down")
	s.cache.EXPECT().Get(s.ctx).Return(nil, redisErr).Once()
	s.storage.EXPECT().ListMenu(s.ctx).Return(items, nil).Once()
	s.cache.EXPECT().Set(s.ctx, items).Return(redisErr).Once()

	actual, err := s.service.List(s.ctx)
	s.Require().NoError(err)
	s.Equal(items, actual)
}

func (s *MenuServiceSuite) TestListDatabaseError() {
	dbErr := errors.New("postgres down")
	s.cache.EXPECT().Get(s.ctx).Return(nil, errors.New("cache miss")).Once()
	s.storage.EXPECT().ListMenu(s.ctx).Return(nil, dbErr).Once()

	items, err := s.service.List(s.ctx)
	s.Empty(items)
	s.ErrorIs(err, dbErr)
}

func (s *MenuServiceSuite) TestGetItems() {
	ids := []int64{1}
	items := []models.MenuItem{{ID: 1, Name: "Латте"}}
	s.storage.EXPECT().GetMenuItems(s.ctx, ids).Return(items, nil).Once()

	actual, err := s.service.GetItems(s.ctx, ids)
	s.Require().NoError(err)
	s.Equal(items, actual)
}
