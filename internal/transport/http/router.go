package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	redisclient "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, redis *redisclient.Client) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.GET("/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		sqlDB, dbErr := db.DB()
		postgresOK := dbErr == nil && sqlDB.PingContext(ctx) == nil
		redisOK := redis.Ping(ctx).Err() == nil

		if postgresOK && redisOK {
			c.JSON(http.StatusOK, gin.H{"status": "ready", "postgres": "ok", "redis": "ok"})
			return
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not_ready", "postgres": readyValue(postgresOK), "redis": readyValue(redisOK)})
	})

	api := router.Group("/api/v1")
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	return router
}

func readyValue(ok bool) string {
	if ok {
		return "ok"
	}
	return "unavailable"
}
