package menuservice

import (
	"errors"

	"coffee/internal/models"
)

func (s *MenuServiceSuite) TestCreate() {
	input := models.MenuInput{Name: "Чай", PriceKopecks: 10000, Available: true}
	expected := models.MenuItem{ID: 1, Name: "Чай", PriceKopecks: 10000, Available: true}
	request := input
	request.Name = "  Чай  "
	cacheErrors := []error{nil, errors.New("redis down")}
	for index := range cacheErrors {
		cacheErr := cacheErrors[index]
		s.storage.EXPECT().CreateMenuItem(s.ctx, input).Return(expected, nil).Once()
		s.cache.EXPECT().Delete(s.ctx).Return(cacheErr).Once()

		item, err := s.service.Create(s.ctx, request)
		s.Require().NoError(err)
		s.Equal(expected, item)
	}
}

func (s *MenuServiceSuite) TestCreateDatabaseError() {
	input := models.MenuInput{Name: "Чай", PriceKopecks: 10000}
	dbErr := errors.New("postgres down")
	s.storage.EXPECT().CreateMenuItem(s.ctx, input).Return(models.MenuItem{}, dbErr).Once()

	item, err := s.service.Create(s.ctx, input)
	s.Empty(item)
	s.ErrorIs(err, dbErr)
}
