package models

import "time"

type Item struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Description string    `gorm:"type:text" json:"description"`
	Link        string    `gorm:"size:500" json:"link"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (Item) TableName() string { return "items" }
