package treasury

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrNoRateFound = errors.New("no valid conversion rate found")

type Client struct {
	httpClient *http.Client
	baseURL    string
}

type ratesResponse struct {
	Data []struct {
		CountryCurrencyDesc string `json:"country_currency_desc"`
		ExchangeRate        string `json:"exchange_rate"`
		RecordDate          string `json:"record_date"`
	} `json:"data"`
}

func NewClient(httpClient *http.Client, baseURL string) *Client {
	return &Client{httpClient: httpClient, baseURL: strings.TrimSpace(baseURL)}
}

func (c *Client) GetRate(ctx context.Context, targetCurrency string, purchaseDate time.Time) (float64, time.Time, error) {
	if strings.TrimSpace(targetCurrency) == "" {
		return 0, time.Time{}, fmt.Errorf("target currency is required")
	}

	u, err := url.Parse(c.baseURL)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("parse base url: %w", err)
	}

	q := u.Query()
	q.Set("format", "json")
	q.Set("fields", "country_currency_desc,exchange_rate,record_date")
	lowerBound := purchaseDate.AddDate(0, -6, 0)
	q.Set("filter", fmt.Sprintf(
		"country_currency_desc:eq:%s,record_date:gte:%s,record_date:lte:%s",
		targetCurrency,
		lowerBound.Format(time.DateOnly),
		purchaseDate.Format(time.DateOnly),
	))
	q.Set("sort", "-record_date")
	q.Set("page[size]", "180")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("build request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("request treasury: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, time.Time{}, fmt.Errorf("treasury response status: %d", resp.StatusCode)
	}

	var parsed ratesResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return 0, time.Time{}, fmt.Errorf("decode treasury response: %w", err)
	}

	for _, entry := range parsed.Data {
		recordDate, err := time.Parse(time.DateOnly, entry.RecordDate)
		if err != nil {
			continue
		}
		if recordDate.After(purchaseDate) {
			continue
		}
		if recordDate.Before(lowerBound) {
			continue
		}
		rate, err := strconv.ParseFloat(strings.TrimSpace(entry.ExchangeRate), 64)
		if err != nil || rate <= 0 {
			continue
		}
		return rate, recordDate, nil
	}

	return 0, time.Time{}, ErrNoRateFound
}
