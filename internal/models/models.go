package models

import (
	"errors"
	"time"
)

const MaxPriceKopecks = 1_000_000_000

var (
	ErrInvalid     = errors.New("invalid input")
	ErrNotFound    = errors.New("not found")
	ErrConflict    = errors.New("conflict")
	ErrUnavailable = errors.New("menu unavailable")
)

type MenuItem struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	PriceKopecks int64  `json:"price_kopecks"`
	Available    bool   `json:"available"`
}

type MenuInput struct {
	Name         string
	PriceKopecks int64
	Available    bool
}

type OrderInput struct {
	Items []Quantity
}

type Quantity struct {
	ItemID   int64 `json:"item_id"`
	Quantity int64 `json:"quantity"`
}

func (item Quantity) Valid() bool {
	return item.ItemID > 0 && item.Quantity > 0 && item.Quantity <= 1000
}

type OrderItem struct {
	ItemID       int64
	Name         string
	PriceKopecks int64
	Quantity     int64
}

type Order struct {
	ID           int64
	Status       string
	TotalKopecks int64
	CreatedAt    time.Time
	Items        []OrderItem
}

type OrderCreated struct {
	EventID string     `json:"event_id"`
	OrderID int64      `json:"order_id"`
	Items   []Quantity `json:"items"`
}

type Stat struct {
	ItemID          int64
	Name            string
	OrderedQuantity int64
}
