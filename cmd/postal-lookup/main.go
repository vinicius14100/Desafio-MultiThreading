package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"postal-lookup-go/internal/api"
	"postal-lookup-go/internal/config"
	"postal-lookup-go/internal/model"
)

func main() {
	postalCode := flag.String("cep", "", "CEP para buscar")
	flag.Parse()

	if *postalCode == "" {
		log.Fatal("CEP é obrigatório. Use -cep=<numero_do_cep>")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar configurações: %v", err)
	}

	// Inicializa o cliente HTTP com as configurações
	client := api.NewClient(cfg.Timeout, cfg.BrasilAPIBase, cfg.ViaCEPBase)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	// Canais para resultados
	brasilAPIChan := make(chan *model.Address)
	viaCEPChan := make(chan *model.Address)

	// Consulta BrasilAPI
	go func() {
		addr, err := client.GetAddressFromBrasilAPI(ctx, *postalCode)
		if err != nil {
			log.Printf("Erro BrasilAPI: %v", err)
			brasilAPIChan <- nil
			return
		}
		log.Printf("BrasilAPI response: %+v", addr)
		brasilAPIChan <- addr
	}()

	// Consulta ViaCEP
	go func() {
		addr, err := client.GetAddressFromViaCEP(ctx, *postalCode)
		if err != nil {
			log.Printf("Erro ViaCEP: %v", err)
			viaCEPChan <- nil
			return
		}
		log.Printf("ViaCEP response: %+v", addr)
		viaCEPChan <- addr
	}()

	// Aguarda primeiro resultado
	select {
	case addr := <-brasilAPIChan:
		if addr == nil {
			fmt.Println("BrasilAPI returned no data")
			return
		}
		fmt.Printf("Resultado mais rápido (%s):\n", addr.Source)
		printAddress(addr)
	case addr := <-viaCEPChan:
		fmt.Printf("Resultado mais rápido (%s):\n", addr.Source)
		printAddress(addr)
	case <-ctx.Done():
		fmt.Println("Timeout: nenhuma API respondeu em tempo hábil")
	}
}

func printAddress(addr *model.Address) {
	fmt.Printf("CEP: %s\n", addr.CEP)
	fmt.Printf("Logradouro: %s\n", addr.Logradouro)
	fmt.Printf("Bairro: %s\n", addr.Bairro)
	fmt.Printf("Cidade: %s\n", addr.Localidade)
	fmt.Printf("UF: %s\n", addr.UF)
	if addr.Complemento != "" {
		fmt.Printf("Complemento: %s\n", addr.Complemento)
	}
}
