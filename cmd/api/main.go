package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/ikarolaborda/web3-service/internal/config"
	"github.com/ikarolaborda/web3-service/internal/ethereum"
	"github.com/ikarolaborda/web3-service/internal/handler"
	"github.com/ikarolaborda/web3-service/internal/middleware"
	"github.com/ikarolaborda/web3-service/internal/service"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ethClient, err := ethereum.NewClient(&cfg.Ethereum)
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer ethClient.Close()

	keystore, err := ethereum.NewKeyStore(cfg.Ethereum.KeystoreDir)
	if err != nil {
		log.Fatalf("Failed to initialize keystore: %v", err)
	}

	walletService := service.NewWalletService(ethClient, keystore)
	txService := service.NewTransactionService(ethClient, keystore)

	healthHandler := handler.NewHealthHandler(ethClient)
	walletHandler := handler.NewWalletHandler(walletService)
	txHandler := handler.NewTransactionHandler(txService)

	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())

	router.GET("/health", healthHandler.Check)

	api := router.Group("/api/v1")
	api.Use(middleware.APIKeyAuth(cfg.Auth.APIKey))
	{
		wallets := api.Group("/wallets")
		{
			wallets.POST("", walletHandler.Create)
			wallets.GET("", walletHandler.List)
			wallets.GET("/:address/balance", walletHandler.GetBalance)
		}

		transactions := api.Group("/transactions")
		{
			transactions.POST("", txHandler.Send)
			transactions.GET("/:hash", txHandler.GetStatus)
		}
	}

	port := cfg.Server.Port
	if port == "" {
		port = "8081"
	}

	log.Printf("Starting web3-service on port %s", port)
	log.Printf("Ethereum RPC: %s", cfg.Ethereum.RPCURL)
	log.Printf("Chain ID: %d", cfg.Ethereum.ChainID)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
		os.Exit(1)
	}
}
