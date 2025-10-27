package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Timeout       time.Duration
	BrasilAPIBase string
	ViaCEPBase    string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	// TIMEOUT_MS (milissegundos)
	timeoutMs := 1000
	if v := os.Getenv("TIMEOUT_MS"); v != "" {
		if t, err := strconv.Atoi(v); err == nil {
			timeoutMs = t
		}
	}

	brApi := os.Getenv("BRASILAPI_BASE")
	if brApi == "" {
		brApi = "https://brasilapi.com.br/api/cep/v1"
	}

	viacep := os.Getenv("VIACEP_BASE")
	if viacep == "" {
		viacep = "http://viacep.com.br/ws"
	}

	return &Config{
		Timeout:       time.Duration(timeoutMs) * time.Millisecond,
		BrasilAPIBase: brApi,
		ViaCEPBase:    viacep,
	}, nil
}
