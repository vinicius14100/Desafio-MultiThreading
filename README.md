# postal-lookup-go

Ferramenta CLI em Go para buscar endereços por CEP utilizando BrasilAPI e ViaCEP em consultas concorrentes e retornando o primeiro resultado disponível.

## Recursos
- Consulta concorrente a BrasilAPI e ViaCEP.
- Unifica respostas diferentes em uma estrutura comum.
- Timeout configurável.

## Estrutura do projeto
- `cmd/postal-lookup/main.go` – entrada do CLI.
- `internal/api/client.go` – cliente HTTP para as APIs externas.
- `internal/model/address.go` – modelagem e unmarshal das respostas das APIs.
- `internal/config` – carregamento das configurações (base URLs e timeout).

## Requisitos
- Go 1.20+ (ou versão compatível instalada)
- Conexão com internet para acessar as APIs

## Como compilar e executar (Windows / PowerShell)
1. Ir para a pasta do projeto:
```powershell
cd 'C:\Users\Vini1\OneDrive\Documentos\PosGo\DesafioMultithread\postal-lookup-go'
```

2. Compilar o binário (recomendado para evitar bloqueio de antivírus no executável temporário criado por `go run`):
```powershell
go build -o .\postal-lookup.exe ./cmd/postal-lookup
```

3. Executar com um CEP de exemplo:
```powershell
.\postal-lookup.exe -cep=01001000
# ou
.\postal-lookup.exe -cep=36506040
```

Se preferir executar sem compilar:
```powershell
go run ./cmd/postal-lookup -cep=01001000
```
OBS: O Windows Defender pode bloquear o executável temporário criado por `go run`. Se ocorrer, use o binário gerado com `go build` ou rode em WSL/container.

## Configuração
O código espera carregar configurações via `internal/config.Load()` contendo pelo menos:
- `BrasilAPIBase` – base URL para BrasilAPI (ex.: `https://brasilapi.com.br/api/cep/v1`)
- `ViaCEPBase` – base URL para ViaCEP (ex.: `https://viacep.com.br/ws`)
- `Timeout` – timeout para requisições (ex.: `2s`)

A maneira exata de fornecer essas configurações depende da implementação em `internal/config` (variáveis de ambiente, arquivo JSON/YAML, etc.). Ajuste conforme necessário.

## Debug e troubleshooting
- Para inspecionar a resposta bruta das APIs, verifique logs no console (os clientes já registram a resposta mapeada).
- Se campos estiverem vazios, verifique `internal/model/address.go` — o unmarshal detecta o formato pela presença de chaves específicas (`state`, `street`, `localidade`, etc.).
- Se o Windows Defender bloquear o binário temporário: use `go build` ou adicione uma exclusão ao Defender (somente se confiar no código).

## Contribuição
- Criar branch, adicionar commits e abrir PR.
- Reportar bugs criando uma issue com passos para reproduzir.

## Licença
MIT (adapte conforme necessário).
