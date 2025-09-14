package news

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Service struct {
	httpClient *http.Client
}

func NewService(client *http.Client) *Service {
	return &Service{
		httpClient: client,
	}
}

type response struct {
	AppNews struct {
		AppID     int    `json:"appid"`
		NewsItems []Item `json:"newsitems"`
	} `json:"appnews"`
}

func (s *Service) Fetch(ctx context.Context, appID, count int) (_ []Item, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("newsService.Fetch: %w", err)
		}
	}()

	url := fmt.Sprintf("https://api.steampowered.com/ISteamNews/GetNewsForApp/v2/?appid=%d&count=%d", appID, count)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var r response
	if err = json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}

	return r.AppNews.NewsItems, nil
}
