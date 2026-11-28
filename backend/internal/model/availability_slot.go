package model

import "time"

type AvailabilitySlot struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	LecturerID uint      `gorm:"not null;index" json:"lecturer_id"`
	Date       string    `gorm:"size:10;not null" json:"date"`
	StartTime  string    `gorm:"size:5;not null" json:"start_time"`
	EndTime    string    `gorm:"size:5;not null" json:"end_time"`
	Quota      int       `gorm:"not null;default:1" json:"quota"`
	Mode       string    `gorm:"size:20" json:"mode"`
	Location   string    `gorm:"size:255" json:"location"`
	IsOpen     bool      `gorm:"default:true" json:"is_open"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
