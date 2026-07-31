package model

import (
	"time"

	"gorm.io/gorm"
)

// Room はチャットルームを表す
type Room struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:255;not null" json:"name"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Chat はルームに紐づく1件の投稿（テキストまたはスタンプ）を表す
type Chat struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	RoomID uint `gorm:"not null;index:idx_chats_room_created" json:"room_id"`
	// Type は "text" または "stamp"
	Type string `gorm:"size:20;not null" json:"type"`
	// Name は投稿者が入力したユーザー名（任意）
	Name string `gorm:"size:255" json:"name"`
	// Content はテキスト本文、またはスタンプIDの文字列
	Content string `gorm:"type:text;not null" json:"content"`
	// IPAddress はHMAC-SHA256でハッシュ化した値を保持する（生IPは保存しない）
	IPAddress string         `gorm:"size:64;column:ip_address" json:"-"`
	CreatedAt time.Time      `gorm:"index:idx_chats_room_created" json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
