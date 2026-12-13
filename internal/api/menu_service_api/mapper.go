package menu_service_api

import (
	"coffee/internal/models"
	"coffee/internal/pb/menu_api"
)

func menuInput(item *menu_api.MenuInput) models.MenuInput {
	return models.MenuInput{
		Name:         item.GetName(),
		PriceKopecks: item.GetPriceKopecks(),
		Available:    item.GetAvailable(),
	}
}

func menuItem(item models.MenuItem) *menu_api.MenuItem {
	return &menu_api.MenuItem{
		Id:           item.ID,
		Name:         item.Name,
		PriceKopecks: item.PriceKopecks,
		Available:    item.Available,
	}
}

func menuResponse(items []models.MenuItem) *menu_api.GetMenuItemsResponse {
	response := &menu_api.GetMenuItemsResponse{}
	for index := range items {
		item := items[index]
		response.Items = append(response.Items, menuItem(item))
	}
	return response
}
