package handler

import (
	"net/http"
	"strconv"

	"go-api-server/model"

	"github.com/gin-gonic/gin"
)

// chatResponse は投稿1件に、リクエスト元と同一IPかどうかのフラグを付与したもの
type chatResponse struct {
	model.Chat
	IsMine bool `json:"is_mine"`
}

// getChatsResponse はリクエスト元IPと投稿一覧をまとめて返す
type getChatsResponse struct {
	Me    string         `json:"me"`
	Chats []chatResponse `json:"chats"`
}

// GetChats は指定ルームの投稿一覧を古い順に返す
func GetChats(c *gin.Context) {
	roomID, err := strconv.Atoi(c.Param("roomId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}

	var chats []model.Chat
	if err := DB.Where("room_id = ?", roomID).Order("id asc").Find(&chats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch chats"})
		return
	}

	me := HashIP(c.ClientIP())
	res := getChatsResponse{Me: me, Chats: make([]chatResponse, len(chats))}
	for i, chat := range chats {
		res.Chats[i] = chatResponse{Chat: chat, IsMine: chat.IPAddress == me}
	}

	c.JSON(http.StatusOK, res)
}

type postChatRequest struct {
	Type    string `json:"type" binding:"required,oneof=text stamp"`
	Name    string `json:"name"`
	Content string `json:"content" binding:"required"`
}

// PostChat はテキストまたはスタンプ(ID指定)の投稿を1件作成する
func PostChat(c *gin.Context) {
	roomID, err := strconv.Atoi(c.Param("roomId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}

	var req postChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name == "" {
		req.Name = "名無し"
	}

	var room model.Room
	if err := DB.First(&room, roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
		return
	}

	chat := model.Chat{
		RoomID:    uint(roomID),
		Type:      req.Type,
		Name:      req.Name,
		Content:   req.Content,
		IPAddress: HashIP(c.ClientIP()),
	}

	if err := DB.Create(&chat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create chat"})
		return
	}

	c.JSON(http.StatusCreated, chat)
}

// DeleteChat は投稿者自身のIPアドレスからのリクエストである場合に限り、指定ルーム内の投稿を1件論理削除する
func DeleteChat(c *gin.Context) {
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

	if chat.IPAddress != HashIP(c.ClientIP()) {
		c.JSON(http.StatusForbidden, gin.H{"error": "you can only delete your own chat"})
		return
	}

	if err := DB.Delete(&chat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete chat"})
		return
	}

	c.Status(http.StatusNoContent)
}
