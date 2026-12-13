package orderservice

import (
	"context"
	"testing"

	"coffee/internal/models"
	"coffee/internal/services/orderservice/mocks"

	"github.com/stretchr/testify/suite"
)

type OrderServiceSuite struct {
	suite.Suite
	ctx      context.Context
	storage  *mocks.Storage
	menu     *mocks.Menu
	producer *mocks.Producer
	service  *Service
	input    models.OrderInput
}

func (s *OrderServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.input = models.OrderInput{Items: []models.Quantity{{ItemID: 1, Quantity: 1}}}
	s.storage = mocks.NewStorage(s.T())
	s.menu = mocks.NewMenu(s.T())
	s.producer = mocks.NewProducer(s.T())
	s.service = New(s.storage, s.menu, s.producer)
}

func TestOrderServiceSuite(t *testing.T) {
	suite.Run(t, new(OrderServiceSuite))
}
