package menuservice

import (
	"errors"

	"coffee/internal/models"
)

func (s *MenuServiceSuite) TestUpdate() {
	input := models.MenuInput{Name: "Латте", PriceKopecks: 25000}
	expected := models.MenuItem{ID: 2, Name: "Латте", PriceKopecks: 25000}
	cacheErrors := []error{nil, errors.New("redis down")}
	for index := range cacheErrors {
		cacheErr := cacheErrors[index]
		s.storage.EXPECT().UpdateMenuItem(s.ctx, expected.ID, input).Return(expected, nil).Once()
		s.cache.EXPECT().Delete(s.ctx).Return(cacheErr).Once()

		item, err := s.service.Update(s.ctx, 2, input)
		s.Require().NoError(err)
		s.Equal(expected, item)
	}
}

func (s *MenuServiceSuite) TestUpdateMissingItem() {
	input := models.MenuInput{Name: "Латте", PriceKopecks: 25000}
	s.storage.EXPECT().UpdateMenuItem(s.ctx, int64(9), input).Return(models.MenuItem{}, models.ErrNotFound).Once()

	item, err := s.service.Update(s.ctx, 9, input)
	s.Empty(item)
	s.ErrorIs(err, models.ErrNotFound)
}
