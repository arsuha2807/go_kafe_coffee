package menuclient

import (
	"context"
	"time"

	"coffee/internal/models"
	"coffee/internal/pb/menu_api"
)

type Client struct {
	RPC menu_api.MenuServiceClient
}

func (client Client) GetItems(ctx context.Context, ids []int64) ([]models.MenuItem, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	response, err := client.RPC.GetMenuItems(ctx, &menu_api.GetMenuItemsRequest{ItemIds: ids})
	if err != nil {
		return nil, err
	}
	items := []models.MenuItem{}
	for index := range response.Items {
		item := response.Items[index]
		items = append(items, models.MenuItem{
			ID:           item.Id,
			Name:         item.Name,
			PriceKopecks: item.PriceKopecks,
			Available:    item.Available,
		})
	}
	return items, nil
}
