package menu_service_api

import (
	"context"

	"coffee/internal/api"
	"coffee/internal/pb/menu_api"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (handler *MenuServiceAPI) GetStatistics(ctx context.Context, request *emptypb.Empty) (*menu_api.StatisticsResponse, error) {
	stats, err := handler.service.Stats(ctx)
	if err != nil {
		return nil, api.Error(err)
	}
	response := &menu_api.StatisticsResponse{}
	for index := range stats {
		stat := stats[index]
		response.Items = append(response.Items, &menu_api.Statistic{
			ItemId:          stat.ItemID,
			Name:            stat.Name,
			OrderedQuantity: stat.OrderedQuantity,
		})
	}
	return response, nil
}
