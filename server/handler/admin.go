package handler

import (
	"net/http"
	"strconv"

	"go-api-server/model"

	"github.com/gin-gonic/gin"
)

// AdminDeleteChat は投稿者に関わらず、指定ルーム内の投稿を1件論理削除する（管理者用）
func AdminDeleteChat(c *gin.Context) {
	roomID, err := strconv.Atoi(c.Param("roomId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}

	chatID, err := strconv.Atoi(c.Param("chatId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	var chat model.Chat
	if err := DB.Where("room_id = ?", roomID).First(&chat, chatID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "chat not found"})
		return
	}

	if err := DB.Delete(&chat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete chat"})
		return
	}

	c.Status(http.StatusNoContent)
}
