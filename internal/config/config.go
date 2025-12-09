package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server   ServerConfig
	Ethereum EthereumConfig
	Auth     AuthConfig
}

type ServerConfig struct {
	Port string
	Env  string
}

type EthereumConfig struct {
	RPCURL      string
	ChainID     int64
	KeystoreDir string
}

type AuthConfig struct {
	APIKey string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8081"),
			Env:  getEnv("SERVER_ENV", "development"),
		},
		Ethereum: EthereumConfig{
			RPCURL:      getEnv("ETHEREUM_RPC_URL", "http://localhost:8545"),
			ChainID:     getEnvAsInt64("ETHEREUM_CHAIN_ID", 1337),
			KeystoreDir: getEnv("ETHEREUM_KEYSTORE_DIR", "./keystore"),
		},
		Auth: AuthConfig{
			APIKey: getEnv("API_KEY", ""),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}
