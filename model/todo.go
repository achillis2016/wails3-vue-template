package model

import "time"

type Todo struct {
	ID        uint      `gorm:"primarykey" json:"id"`
	Title     string    `gorm:"not null;size:200" json:"title"`
	Done      bool      `gorm:"default:false" json:"done"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
