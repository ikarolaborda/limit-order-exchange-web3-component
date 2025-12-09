# Web3 Service

A Go-based microservice for Ethereum/Web3 operations, designed to work with the Limit Order Exchange application.

## Features

- Wallet creation and management
- ETH balance queries
- Transaction sending and status tracking
- Secure keystore management
- API key authentication

## Architecture

This service follows Clean Architecture principles with SOLID design:

```
cmd/api/          - Application entry point
internal/
  config/         - Configuration management
  domain/         - Domain models and DTOs
  ethereum/       - go-ethereum wrapper
  handler/        - HTTP handlers
  middleware/     - HTTP middleware
  service/        - Business logic
```

## API Endpoints

### Health
- `GET /health` - Service health check (no auth required)

### Wallets
- `POST /api/v1/wallets` - Create new wallet
- `GET /api/v1/wallets` - List all wallets
- `GET /api/v1/wallets/:address/balance` - Get wallet balance

### Transactions
- `POST /api/v1/transactions` - Send ETH transaction
- `GET /api/v1/transactions/:hash` - Get transaction status

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| SERVER_PORT | HTTP server port | 8081 |
| SERVER_ENV | Environment (development/production) | development |
| ETHEREUM_RPC_URL | Ethereum JSON-RPC endpoint | http://localhost:8545 |
| ETHEREUM_CHAIN_ID | Ethereum chain ID | 1337 |
| ETHEREUM_KEYSTORE_DIR | Directory for keystore files | ./keystore |
| API_KEY | API key for authentication | (empty) |

## Development

### Prerequisites
- Go 1.23+
- Docker & Docker Compose

### Running locally

```bash
cp .env.example .env
go mod download
go run ./cmd/api
```

### Running with Docker

```bash
docker build -t web3-service -f docker/Dockerfile .
docker run -p 8081:8081 --env-file .env web3-service
```

## Security

- API key authentication for all /api/* endpoints
- Private keys stored in encrypted keystore files
- Internal Docker network only (not exposed to internet)
- Password required for transaction signing
