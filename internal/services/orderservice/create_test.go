package orderservice

import (
	"errors"

	"coffee/internal/models"

	"github.com/stretchr/testify/mock"
)

func (s *OrderServiceSuite) TestCreateOrder() {
	items := []models.MenuItem{
		{ID: 3, Name: "Печенье", PriceKopecks: 18000, Available: true},
		{ID: 1, Name: "Капучино", PriceKopecks: 22000, Available: true},
	}
	s.menu.EXPECT().GetItems(s.ctx, []int64{1, 3}).Return(items, nil).Once()
	expected := models.Order{
		Status:       "created",
		TotalKopecks: 62000,
		Items: []models.OrderItem{
			{ItemID: 1, Name: "Капучино", PriceKopecks: 22000, Quantity: 2},
			{ItemID: 3, Name: "Печенье", PriceKopecks: 18000, Quantity: 1},
		},
	}
	saved := expected
	saved.ID = 10
	s.storage.EXPECT().SaveOrder(s.ctx, expected).Return(saved, nil).Once()
	s.producer.EXPECT().SendOrderCreated(s.ctx, saved.ID, []models.Quantity{
		{ItemID: 1, Quantity: 2},
		{ItemID: 3, Quantity: 1},
	}).Return(nil).Once()
	order, err := s.service.Create(s.ctx, models.OrderInput{Items: []models.Quantity{
		{ItemID: 1, Quantity: 1},
		{ItemID: 3, Quantity: 1},
		{ItemID: 1, Quantity: 1},
	}})
	s.Require().NoError(err)
	s.Equal(saved, order)
	items[1].PriceKopecks = 99999
	s.Equal(int64(22000), order.Items[0].PriceKopecks)
}

func (s *OrderServiceSuite) TestOrderSavedWhenKafkaIsDown() {
	menu := []models.MenuItem{{ID: 1, Available: true, PriceKopecks: 100}}
	s.menu.EXPECT().GetItems(s.ctx, []int64{1}).Return(menu, nil).Once()
	s.storage.EXPECT().SaveOrder(s.ctx, mock.Anything).Return(models.Order{ID: 5}, nil).Once()
	s.producer.EXPECT().SendOrderCreated(s.ctx, int64(5), s.input.Items).Return(errors.New("kafka down")).Once()

	order, err := s.service.Create(s.ctx, s.input)
	s.Require().NoError(err)
	s.Require().Equal(int64(5), order.ID)
}

func (s *OrderServiceSuite) TestMissingItem() {
	s.menu.EXPECT().GetItems(s.ctx, []int64{1}).Return(nil, nil).Once()
	order, err := s.service.Create(s.ctx, s.input)
	s.Empty(order)
	s.ErrorIs(err, models.ErrConflict)
}

func (s *OrderServiceSuite) TestUnavailableItem() {
	menu := []models.MenuItem{{ID: 1, PriceKopecks: 100, Available: false}}
	s.menu.EXPECT().GetItems(s.ctx, []int64{1}).Return(menu, nil).Once()
	order, err := s.service.Create(s.ctx, s.input)
	s.Empty(order)
	s.ErrorIs(err, models.ErrConflict)
}

func (s *OrderServiceSuite) TestMenuError() {
	s.menu.EXPECT().GetItems(s.ctx, []int64{1}).Return(nil, errors.New("timeout")).Once()
	order, err := s.service.Create(s.ctx, s.input)
	s.Empty(order)
	s.ErrorIs(err, models.ErrUnavailable)
}

func (s *OrderServiceSuite) TestInvalidPrice() {
	invalidPrices := []int64{0, models.MaxPriceKopecks + 1}
	for index := range invalidPrices {
		price := invalidPrices[index]
		menu := []models.MenuItem{{ID: 1, Available: true, PriceKopecks: price}}
		s.menu.EXPECT().GetItems(s.ctx, []int64{1}).Return(menu, nil).Once()
		order, err := s.service.Create(s.ctx, s.input)
		s.Empty(order)
		s.ErrorIs(err, models.ErrUnavailable)
	}
}

func (s *OrderServiceSuite) TestSaveError() {
	menu := []models.MenuItem{{ID: 1, Available: true, PriceKopecks: 100}}
	dbErr := errors.New("postgres down")
	s.menu.EXPECT().GetItems(s.ctx, []int64{1}).Return(menu, nil).Once()
	s.storage.EXPECT().SaveOrder(s.ctx, mock.Anything).Return(models.Order{}, dbErr).Once()

	order, err := s.service.Create(s.ctx, s.input)
	s.Empty(order)
	s.ErrorIs(err, dbErr)
}

func (s *OrderServiceSuite) TestMaximumOrderTotal() {
	var ids []int64
	var items []models.MenuItem
	var input models.OrderInput
	expected := models.Order{Status: "created", TotalKopecks: 100_000_000_000_000}
	for id := int64(1); id <= 100; id++ {
		ids = append(ids, id)
		items = append(items, models.MenuItem{ID: id, PriceKopecks: models.MaxPriceKopecks, Available: true})
		input.Items = append(input.Items, models.Quantity{ItemID: id, Quantity: 1000})
		expected.Items = append(expected.Items, models.OrderItem{ItemID: id, PriceKopecks: models.MaxPriceKopecks, Quantity: 1000})
	}

	saved := expected
	saved.ID = 10
	s.menu.EXPECT().GetItems(s.ctx, ids).Return(items, nil).Once()
	s.storage.EXPECT().SaveOrder(s.ctx, expected).Return(saved, nil).Once()
	s.producer.EXPECT().SendOrderCreated(s.ctx, saved.ID, input.Items).Return(nil).Once()

	order, err := s.service.Create(s.ctx, input)
	s.Require().NoError(err)
	s.Equal(saved, order)
}
