package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/ikarolaborda/web3-service/internal/config"
	"github.com/ikarolaborda/web3-service/internal/ethereum"
	"github.com/ikarolaborda/web3-service/internal/handler"
	"github.com/ikarolaborda/web3-service/internal/logger"
	"github.com/ikarolaborda/web3-service/internal/middleware"
	"github.com/ikarolaborda/web3-service/internal/service"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/ikarolaborda/web3-service/docs"
)

// @title           Web3 Service API
// @version         1.0
// @description     Ethereum wallet and transaction management service for the Limit Order Exchange platform.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8081
// @BasePath  /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	// Initialize Kafka logger
	appLogger := logger.New(logger.Config{
		Brokers:     cfg.Kafka.Brokers,
		Topic:       cfg.Kafka.Topic,
		ServiceName: "web3-service",
		Enabled:     cfg.Kafka.Enabled,
	})
	defer appLogger.Close()

	appLogger.Info("Starting web3-service", map[string]interface{}{
		"port":     cfg.Server.Port,
		"env":      cfg.Server.Env,
		"rpc_url":  cfg.Ethereum.RPCURL,
		"chain_id": cfg.Ethereum.ChainID,
	})

	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ethClient, err := ethereum.NewClient(&cfg.Ethereum)
	if err != nil {
		appLogger.Error("Failed to connect to Ethereum client", map[string]interface{}{
			"error": err.Error(),
		})
		log.Fatalf("Failed to connect to Ethereum client: %v", err)
	}
	defer ethClient.Close()

	keystore, err := ethereum.NewKeyStore(cfg.Ethereum.KeystoreDir)
	if err != nil {
		appLogger.Error("Failed to initialize keystore", map[string]interface{}{
			"error":        err.Error(),
			"keystore_dir": cfg.Ethereum.KeystoreDir,
		})
		log.Fatalf("Failed to initialize keystore: %v", err)
	}

	walletService := service.NewWalletService(ethClient, keystore)
	txService := service.NewTransactionService(ethClient, keystore)

	healthHandler := handler.NewHealthHandler(ethClient)
	walletHandler := handler.NewWalletHandler(walletService)
	txHandler := handler.NewTransactionHandler(txService)

	router := gin.New()
	router.Use(logger.RequestLoggingMiddleware(appLogger))
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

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
	log.Printf("Swagger docs: http://localhost:%s/swagger/index.html", port)
	log.Printf("Ethereum RPC: %s", cfg.Ethereum.RPCURL)
	log.Printf("Chain ID: %d", cfg.Ethereum.ChainID)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
		os.Exit(1)
	}
}
