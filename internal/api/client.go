package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"postal-lookup-go/internal/model"
	"time"
)

type Client struct {
	client        *http.Client
	brasilAPIBase string
	viaCEPBase    string
}

func NewClient(timeout time.Duration, brasilAPIBase, viaCEPBase string) *Client {
	return &Client{
		client: &http.Client{
			Timeout: timeout,
		},
		brasilAPIBase: brasilAPIBase,
		viaCEPBase:    viaCEPBase,
	}
}

func (c *Client) GetAddressFromBrasilAPI(ctx context.Context, cep string) (*model.Address, error) {
	url := fmt.Sprintf("%s/%s", c.brasilAPIBase, cep)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("BrasilAPI status code: %d", resp.StatusCode)
	}

	var address model.Address
	if err := json.NewDecoder(resp.Body).Decode(&address); err != nil {
		return nil, err
	}

	address.Source = "BrasilAPI"
	return &address, nil
}

func (c *Client) GetAddressFromViaCEP(ctx context.Context, cep string) (*model.Address, error) {
	url := fmt.Sprintf("%s/%s/json", c.viaCEPBase, cep)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ViaCEP status code: %d", resp.StatusCode)
	}

	var address model.Address
	if err := json.NewDecoder(resp.Body).Decode(&address); err != nil {
		return nil, err
	}

	address.Source = "ViaCEP"
	return &address, nil
}
