package treasury

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetRateBuildsFilterWithSixMonthWindow(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		filter := r.URL.Query().Get("filter")
		if !strings.Contains(filter, "country_currency_desc:eq:Brazil-Real") {
			t.Fatalf("unexpected filter currency: %s", filter)
		}
		if !strings.Contains(filter, "record_date:gte:2024-10-20") {
			t.Fatalf("missing lower bound in filter: %s", filter)
		}
		if !strings.Contains(filter, "record_date:lte:2025-04-20") {
			t.Fatalf("missing upper bound in filter: %s", filter)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"country_currency_desc":"Brazil-Real","exchange_rate":"5.00","record_date":"2025-04-20"}]}`))
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)
	_, _, err := client.GetRate(context.Background(), "Brazil-Real", time.Date(2025, 4, 20, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestGetRatePicksLatestValidWithinSixMonths(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
  "data": [
    {"country_currency_desc":"Brazil-Real","exchange_rate":"4.80","record_date":"2025-02-01"},
    {"country_currency_desc":"Brazil-Real","exchange_rate":"4.70","record_date":"2024-09-01"}
  ]
}`))
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)
	rate, recordDate, err := client.GetRate(context.Background(), "Brazil-Real", time.Date(2025, 2, 10, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rate != 4.8 {
		t.Fatalf("expected rate 4.8, got %.2f", rate)
	}
	if recordDate.Format(time.DateOnly) != "2025-02-01" {
		t.Fatalf("unexpected record date %s", recordDate.Format(time.DateOnly))
	}
}

func TestGetRateReturnsErrorWhenNoValidRate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
  "data": [
    {"country_currency_desc":"Brazil-Real","exchange_rate":"4.20","record_date":"2024-01-01"}
  ]
}`))
	}))
	defer server.Close()

	client := NewClient(server.Client(), server.URL)
	_, _, err := client.GetRate(context.Background(), "Brazil-Real", time.Date(2025, 2, 10, 0, 0, 0, 0, time.UTC))
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}
