package menuservice

import (
	"errors"
	"strings"

	"coffee/internal/models"
)

func (s *MenuServiceSuite) TestStats() {
	stats := []models.Stat{{ItemID: 1, OrderedQuantity: 2}}
	s.storage.EXPECT().Stats(s.ctx).Return(stats, nil).Once()

	actual, err := s.service.Stats(s.ctx)
	s.Require().NoError(err)
	s.Equal(stats, actual)
}

func (s *MenuServiceSuite) TestHandleEvent() {
	event := models.OrderCreated{EventID: "x", OrderID: 1, Items: []models.Quantity{{ItemID: 1, Quantity: 2}}}
	s.storage.EXPECT().ApplyEvent(s.ctx, event).Return(nil).Once()
	s.NoError(s.service.HandleEvent(s.ctx, event))
}

func (s *MenuServiceSuite) TestEventDatabaseError() {
	event := models.OrderCreated{EventID: "x", OrderID: 1, Items: []models.Quantity{{ItemID: 1, Quantity: 2}}}
	dbErr := errors.New("postgres down")
	s.storage.EXPECT().ApplyEvent(s.ctx, event).Return(dbErr).Once()
	s.ErrorIs(s.service.HandleEvent(s.ctx, event), dbErr)
}

func (s *MenuServiceSuite) TestInvalidEvent() {
	items := []models.Quantity{{ItemID: 1, Quantity: 1}}
	events := []models.OrderCreated{
		{},
		{EventID: strings.Repeat("x", 129), OrderID: 1, Items: items},
		{EventID: "x", Items: items},
		{EventID: "x", OrderID: 1},
		{EventID: "x", OrderID: 1, Items: make([]models.Quantity, 101)},
	}
	for index := range events {
		event := events[index]
		s.ErrorIs(s.service.HandleEvent(s.ctx, event), models.ErrInvalid)
	}
}

func (s *MenuServiceSuite) TestInvalidEventItems() {
	cases := [][]models.Quantity{
		{{ItemID: 0, Quantity: 1}},
		{{ItemID: 1, Quantity: 0}},
		{{ItemID: 1, Quantity: 1001}},
		{{ItemID: 1, Quantity: 1}, {ItemID: 1, Quantity: 1}},
	}
	for index := range cases {
		items := cases[index]
		event := models.OrderCreated{EventID: "x", OrderID: 1, Items: items}
		s.ErrorIs(s.service.HandleEvent(s.ctx, event), models.ErrInvalid)
	}
}
