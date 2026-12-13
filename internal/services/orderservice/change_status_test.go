package orderservice

import "coffee/internal/models"

func (s *OrderServiceSuite) TestStartPreparing() {
	order := models.Order{ID: 1, Status: "created"}
	expected := models.Order{ID: 1, Status: "preparing"}
	s.storage.EXPECT().GetOrder(s.ctx, order.ID).Return(order, nil).Once()
	s.storage.EXPECT().SetStatus(s.ctx, order.ID, "created", "preparing").Return(expected, nil).Once()

	actual, err := s.service.ChangeStatus(s.ctx, 1, "preparing")
	s.Require().NoError(err)
	s.Equal(expected, actual)
}

func (s *OrderServiceSuite) TestOrderReady() {
	order := models.Order{ID: 1, Status: "preparing"}
	expected := models.Order{ID: 1, Status: "ready"}
	s.storage.EXPECT().GetOrder(s.ctx, order.ID).Return(order, nil).Once()
	s.storage.EXPECT().SetStatus(s.ctx, order.ID, "preparing", "ready").Return(expected, nil).Once()

	actual, err := s.service.ChangeStatus(s.ctx, 1, "ready")
	s.Require().NoError(err)
	s.Equal(expected, actual)
}

func (s *OrderServiceSuite) TestWrongStatusOrder() {
	cases := []struct{ from, to string }{
		{"created", "ready"},
		{"ready", "preparing"},
		{"preparing", "preparing"},
	}
	for index := range cases {
		transition := cases[index]
		order := models.Order{ID: 1, Status: transition.from}
		s.storage.EXPECT().GetOrder(s.ctx, order.ID).Return(order, nil).Once()
		updated, err := s.service.ChangeStatus(s.ctx, order.ID, transition.to)
		s.Empty(updated)
		s.ErrorIs(err, models.ErrConflict)
	}
}

func (s *OrderServiceSuite) TestInvalidStatusRequest() {
	order, err := s.service.ChangeStatus(s.ctx, 1, "cancelled")
	s.Empty(order)
	s.ErrorIs(err, models.ErrInvalid)
	order, err = s.service.ChangeStatus(s.ctx, 0, "preparing")
	s.Empty(order)
	s.ErrorIs(err, models.ErrInvalid)
}

func (s *OrderServiceSuite) TestChangeMissingOrder() {
	s.storage.EXPECT().GetOrder(s.ctx, int64(1)).Return(models.Order{}, models.ErrNotFound).Once()
	order, err := s.service.ChangeStatus(s.ctx, 1, "preparing")
	s.Empty(order)
	s.ErrorIs(err, models.ErrNotFound)
}
