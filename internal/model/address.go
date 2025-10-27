package model

import (
	"encoding/json"
	"fmt"
)

type Address struct {
	Source string `json:"-"`

	// Campos compartilhados entre as APIs (nomes do ViaCEP)
	CEP         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"` // Cidade
	UF          string `json:"uf"`
	IBGE        string `json:"ibge"`

	// Campos específicos BrasilAPI
	Estado       string `json:"state"`
	Cidade       string `json:"city"`
	Rua          string `json:"street"`
	Neighborhood string `json:"neighborhood"`
}

func (a *Address) UnmarshalJSON(data []byte) error {
	// Estrutura temporária para BrasilAPI
	type BrasilAPIResponse struct {
		CEP          string `json:"cep"`
		State        string `json:"state"`
		City         string `json:"city"`
		Neighborhood string `json:"neighborhood"`
		Street       string `json:"street"`
	}

	// Estrutura temporária para ViaCEP
	type ViaCEPResponse struct {
		CEP         string `json:"cep"`
		Logradouro  string `json:"logradouro"`
		Complemento string `json:"complemento"`
		Bairro      string `json:"bairro"`
		Localidade  string `json:"localidade"`
		UF          string `json:"uf"`
		IBGE        string `json:"ibge"`
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if _, ok := raw["state"]; ok || raw["street"] != nil || raw["city"] != nil {
		var brasilAPI BrasilAPIResponse
		if err := json.Unmarshal(data, &brasilAPI); err == nil {
			a.CEP = brasilAPI.CEP
			a.Estado = brasilAPI.State
			a.Cidade = brasilAPI.City
			a.Logradouro = brasilAPI.Street
			a.Bairro = brasilAPI.Neighborhood
			a.UF = brasilAPI.State
			return nil
		}
	}

	if _, ok := raw["localidade"]; ok || raw["logradouro"] != nil || raw["uf"] != nil {
		var viaCEP ViaCEPResponse
		if err := json.Unmarshal(data, &viaCEP); err == nil {
			a.CEP = viaCEP.CEP
			a.Logradouro = viaCEP.Logradouro
			a.Complemento = viaCEP.Complemento
			a.Bairro = viaCEP.Bairro
			a.Localidade = viaCEP.Localidade
			a.UF = viaCEP.UF
			a.IBGE = viaCEP.IBGE
			return nil
		}
	}

	return fmt.Errorf("formato de resposta não reconhecido")
}
