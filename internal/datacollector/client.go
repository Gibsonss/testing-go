package datacollector

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type ExampleSlide struct {
	Title string   `json:"title"`
	Type  string   `json:"type"`
	Items []string `json:"items"`
}

type ExampleSlideshow struct {
	Title  string         `json:"title"`
	Author string         `json:"author"`
	Date   string         `json:"date"`
	Slides []ExampleSlide `json:"slides"`
}

type ExampleData struct {
	Slideshow ExampleSlideshow `json:"slideshow"`
}

func FetchData(ctx context.Context) (*ExampleData, error) {
	client := http.Client{}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://httpbin.org/json", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var data ExampleData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	return &data, nil
}
