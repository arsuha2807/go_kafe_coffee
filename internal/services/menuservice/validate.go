package menuservice

import (
	"unicode/utf8"

	"coffee/internal/models"
)

func validateItem(input models.MenuInput) error {
	length := utf8.RuneCountInString(input.Name)
	if length == 0 || length > 120 {
		return models.ErrInvalid
	}
	if input.PriceKopecks <= 0 || input.PriceKopecks > models.MaxPriceKopecks {
		return models.ErrInvalid
	}
	return nil
}

func validateIDs(ids []int64) error {
	if len(ids) == 0 || len(ids) > 100 {
		return models.ErrInvalid
	}
	for index := range ids {
		if ids[index] <= 0 {
			return models.ErrInvalid
		}
	}
	return nil
}

func validateEvent(event models.OrderCreated) error {
	if event.EventID == "" || len(event.EventID) > 128 {
		return models.ErrInvalid
	}
	if event.OrderID <= 0 || len(event.Items) == 0 || len(event.Items) > 100 {
		return models.ErrInvalid
	}
	seen := make(map[int64]bool)
	for index := range event.Items {
		item := event.Items[index]
		if !item.Valid() || seen[item.ItemID] {
			return models.ErrInvalid
		}
		seen[item.ItemID] = true
	}
	return nil
}
