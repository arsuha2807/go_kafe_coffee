package menuservice

import (
	"strings"

	"coffee/internal/models"
)

func (s *MenuServiceSuite) TestInvalidMenuItem() {
	inputs := []models.MenuInput{
		{},
		{Name: " ", PriceKopecks: 1},
		{Name: strings.Repeat("я", 121), PriceKopecks: 1},
		{Name: "Кофе", PriceKopecks: 0},
		{Name: "Кофе", PriceKopecks: models.MaxPriceKopecks + 1},
	}
	for index := range inputs {
		input := inputs[index]
		item, err := s.service.Create(s.ctx, input)
		s.Empty(item)
		s.ErrorIs(err, models.ErrInvalid)
		item, err = s.service.Update(s.ctx, 1, input)
		s.Empty(item)
		s.ErrorIs(err, models.ErrInvalid)
	}
}

func (s *MenuServiceSuite) TestInvalidID() {
	input := models.MenuInput{Name: "Чай", PriceKopecks: 10000}
	invalidIDs := []int64{0, -1}
	for index := range invalidIDs {
		id := invalidIDs[index]
		item, err := s.service.Update(s.ctx, id, input)
		s.Empty(item)
		s.ErrorIs(err, models.ErrInvalid)
	}
	invalidLists := [][]int64{nil, {}, make([]int64, 101), {0}, {-1}}
	for index := range invalidLists {
		ids := invalidLists[index]
		items, err := s.service.GetItems(s.ctx, ids)
		s.Empty(items)
		s.ErrorIs(err, models.ErrInvalid)
	}
}
