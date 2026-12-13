package orderservice

import "coffee/internal/models"

func groupItems(items []models.Quantity) ([]models.Quantity, error) {
	if len(items) == 0 || len(items) > 100 {
		return nil, models.ErrInvalid
	}
	var grouped []models.Quantity
	for index := range items {
		item := items[index]
		if !item.Valid() {
			return nil, models.ErrInvalid
		}

		position := findItem(grouped, item.ItemID)
		if position == -1 {
			grouped = append(grouped, item)
			continue
		}
		grouped[position].Quantity += item.Quantity
		if grouped[position].Quantity > 1000 {
			return nil, models.ErrInvalid
		}
	}
	return grouped, nil
}

func findItem(items []models.Quantity, id int64) int {
	for index := range items {
		if items[index].ItemID == id {
			return index
		}
	}
	return -1
}
