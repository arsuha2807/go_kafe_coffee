package orderservice

import "coffee/internal/models"

func (s *OrderServiceSuite) TestInvalidItems() {
	cases := [][]models.Quantity{
		nil,
		make([]models.Quantity, 101),
		{{ItemID: 0, Quantity: 1}},
		{{ItemID: -1, Quantity: 1}},
		{{ItemID: 1, Quantity: 0}},
		{{ItemID: 1, Quantity: -1}},
		{{ItemID: 1, Quantity: 1001}},
		{{ItemID: 1, Quantity: 900}, {ItemID: 1, Quantity: 101}},
	}
	for index := range cases {
		items := cases[index]
		order, err := s.service.Create(s.ctx, models.OrderInput{Items: items})
		s.Empty(order)
		s.ErrorIs(err, models.ErrInvalid)
	}
}
