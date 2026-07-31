package handler

import (
	"net/http"
	"strconv"

	"go-api-server/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DB はmain側で初期化されたコネクションをハンドラから利用するために設定する
var DB *gorm.DB

// ListRooms は削除されていないルーム一覧を返す
func ListRooms(c *gin.Context) {
	var rooms []model.Room
	if err := DB.Order("id asc").Find(&rooms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch rooms"})
		return
	}

	c.JSON(http.StatusOK, rooms)
}

type createRoomRequest struct {
	Name string `json:"name" binding:"required"`
}

// CreateRoom は新しいルームを作成する
func CreateRoom(c *gin.Context) {
	var req createRoomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	room := model.Room{Name: req.Name}
	if err := DB.Create(&room).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create room"})
		return
	}

	c.JSON(http.StatusCreated, room)
}

// GetRoom は指定IDのルームを1件返す
func GetRoom(c *gin.Context) {
	roomID, err := strconv.Atoi(c.Param("roomId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}

	var room model.Room
	if err := DB.First(&room, roomID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
		return
	}

	c.JSON(http.StatusOK, room)
}

// DeleteRoom は指定IDのルームを論理削除する
func DeleteRoom(c *gin.Context) {
	roomID, err := strconv.Atoi(c.Param("roomId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid room id"})
		return
	}

	result := DB.Delete(&model.Room{}, roomID)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete room"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
		return
	}

	c.Status(http.StatusNoContent)
}
