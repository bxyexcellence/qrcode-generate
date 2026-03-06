package models

import "time"

type QRCode struct {
	ID             string    `json:"id" gorm:"type:varchar(36);primaryKey"`
	URL            string    `json:"url" gorm:"type:text;not null"`
	QRCodePath     string    `json:"qrcode_path" gorm:"type:varchar(255)"`
	Platform       string    `json:"platform" gorm:"type:varchar(50);default:'taobao';index"`
	CreatorID      string    `json:"creator_id" gorm:"type:varchar(36);index"`
	CreatorUsername string    `json:"creator_username" gorm:"type:varchar(100)"`
	CreatedAt      time.Time `json:"created_at"`
}

// TableName 指定表名
func (QRCode) TableName() string {
	return "qrcodes"
}

type QRCodeResponse struct {
	ID             string `json:"id"`
	URL            string `json:"url"`
	QRCodeURL      string `json:"qrcode_url"`
	Platform       string `json:"platform"`
	CreatorID      string `json:"creator_id"`
	CreatorUsername string `json:"creator_username"`
	CreatedAt      string `json:"created_at"`
}

