package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetAddressFromBrasilAPI(t *testing.T) {

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
            "cep": "01153000",
            "state": "SP",
            "city": "São Paulo",
            "neighborhood": "Barra Funda",
            "street": "Rua Vitorino Carmilo"
        }`))
	}))
	defer ts.Close()

	client := NewClient(5*time.Second, ts.URL, "")
	ctx := context.Background()

	address, err := client.GetAddressFromBrasilAPI(ctx, "01153000")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if address.Source != "BrasilAPI" {
		t.Errorf("Expected source 'BrasilAPI', got %s", address.Source)
	}
	if address.Logradouro != "Rua Vitorino Carmilo" {
		t.Errorf("Expected street 'Rua Vitorino Carmilo', got %s", address.Logradouro)
	}
}

func TestGetAddressFromViaCEP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
            "cep": "01153-000",
            "logradouro": "Rua Vitorino Carmilo",
            "bairro": "Barra Funda",
            "localidade": "São Paulo",
            "uf": "SP"
        }`))
	}))
	defer ts.Close()

	client := NewClient(5*time.Second, "", ts.URL)
	ctx := context.Background()

	address, err := client.GetAddressFromViaCEP(ctx, "01153000")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if address.Source != "ViaCEP" {
		t.Errorf("Expected source 'ViaCEP', got %s", address.Source)
	}
	if address.Logradouro != "Rua Vitorino Carmilo" {
		t.Errorf("Expected street 'Rua Vitorino Carmilo', got %s", address.Logradouro)
	}
}
