package main

import (
	"log"
	"net/http"

	"go-api-server/handler"

	"github.com/gin-gonic/gin"
)

// setupRouter はginのルーティングを構築する
func setupRouter() *gin.Engine {
	router := gin.Default()
	// nginxリバースプロキシ経由のX-Forwarded-Forのみ信頼し、送信元IP偽装を防ぐ
	if err := router.SetTrustedProxies([]string{"172.16.0.0/12", "10.0.0.0/8", "192.168.0.0/16"}); err != nil {
		log.Fatalf("failed to set trusted proxies: %v", err)
	}

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	api := router.Group("/api")
	{
		rooms := api.Group("/rooms")
		rooms.GET("", handler.ListRooms)
		rooms.POST("", handler.CreateRoom)
		rooms.GET("/:roomId", handler.GetRoom)
		rooms.DELETE("/:roomId", handler.DeleteRoom)

		chats := rooms.Group("/:roomId/chats")
		chats.GET("", handler.GetChats)
		chats.POST("", handler.PostChat)
		chats.DELETE("/:chatId", handler.DeleteChat)
	}

	return router
}
