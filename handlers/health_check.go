package handlers

import (
	"fmt"

	"github.com/fachri10xers/code-rabbit/config"
	"github.com/gin-gonic/gin"
)

type HealthCheckHandler struct{}

func (handler HealthCheckHandler) Index(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": fmt.Sprintf("secure alive: %v", config.Get().Platform.Version),
	})
}
