package orderservice

import (
	"context"
	"log"

	"coffee/internal/models"
)

func (service *Service) Create(ctx context.Context, input models.OrderInput) (models.Order, error) {
	items, err := groupItems(input.Items)
	if err != nil {
		return models.Order{}, err
	}

	var itemIDs []int64
	for index := range items {
		itemIDs = append(itemIDs, items[index].ItemID)
	}
	menu, err := service.menu.GetItems(ctx, itemIDs)
	if err != nil {
		return models.Order{}, models.ErrUnavailable
	}

	order, err := buildOrder(items, menu)
	if err != nil {
		return models.Order{}, err
	}
	savedOrder, err := service.storage.SaveOrder(ctx, order)
	if err != nil {
		return models.Order{}, err
	}

	err = service.producer.SendOrderCreated(ctx, savedOrder.ID, items)
	if err != nil {
		log.Printf("Kafka: order %d: %v", savedOrder.ID, err)
	}
	return savedOrder, nil
}

func buildOrder(items []models.Quantity, menu []models.MenuItem) (models.Order, error) {
	order := models.Order{Status: "created"}
	for index := range items {
		requested := items[index]
		product := findProduct(menu, requested.ItemID)
		if !product.Available {
			return models.Order{}, models.ErrConflict
		}
		if product.PriceKopecks <= 0 || product.PriceKopecks > models.MaxPriceKopecks {
			return models.Order{}, models.ErrUnavailable
		}
		order.TotalKopecks += product.PriceKopecks * requested.Quantity
		order.Items = append(order.Items, models.OrderItem{
			ItemID:       product.ID,
			Name:         product.Name,
			PriceKopecks: product.PriceKopecks,
			Quantity:     requested.Quantity,
		})
	}
	return order, nil
}

func findProduct(menu []models.MenuItem, id int64) models.MenuItem {
	for index := range menu {
		if menu[index].ID == id {
			return menu[index]
		}
	}
	return models.MenuItem{}
}
