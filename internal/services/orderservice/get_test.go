package orderservice

import (
	"errors"

	"coffee/internal/models"
)

func (s *OrderServiceSuite) TestGetOrder() {
	order := models.Order{ID: 1, Status: "created"}
	s.storage.EXPECT().GetOrder(s.ctx, order.ID).Return(order, nil).Once()
	actual, err := s.service.Get(s.ctx, order.ID)
	s.Require().NoError(err)
	s.Equal(order, actual)
}

func (s *OrderServiceSuite) TestGetOrderErrors() {
	order, err := s.service.Get(s.ctx, 0)
	s.Empty(order)
	s.ErrorIs(err, models.ErrInvalid)

	s.storage.EXPECT().GetOrder(s.ctx, int64(1)).Return(models.Order{}, models.ErrNotFound).Once()
	order, err = s.service.Get(s.ctx, 1)
	s.Empty(order)
	s.ErrorIs(err, models.ErrNotFound)
}

func (s *OrderServiceSuite) TestListOrders() {
	orders := []models.Order{{ID: 2}, {ID: 1}}
	s.storage.EXPECT().ListOrders(s.ctx).Return(orders, nil).Once()
	actual, err := s.service.List(s.ctx)
	s.Require().NoError(err)
	s.Equal(orders, actual)
}

func (s *OrderServiceSuite) TestListOrdersError() {
	dbErr := errors.New("postgres down")
	s.storage.EXPECT().ListOrders(s.ctx).Return(nil, dbErr).Once()
	orders, err := s.service.List(s.ctx)
	s.Empty(orders)
	s.ErrorIs(err, dbErr)
}
