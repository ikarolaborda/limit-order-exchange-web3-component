package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ikarolaborda/web3-service/internal/ethereum"
)

type HealthHandler struct {
	client *ethereum.Client
}

func NewHealthHandler(client *ethereum.Client) *HealthHandler {
	return &HealthHandler{client: client}
}

func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	blockNumber, err := h.client.GetBlockNumber(ctx)
	ethereumStatus := "connected"
	if err != nil {
		ethereumStatus = "disconnected"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "web3-service",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"ethereum": gin.H{
			"status":       ethereumStatus,
			"block_number": blockNumber,
		},
	})
}
