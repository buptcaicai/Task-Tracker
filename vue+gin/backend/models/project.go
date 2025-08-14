package models

import (
   "time"

   "gorm.io/gorm"
)

type ProjectStatus string

const (
   ProjectStatusActive   ProjectStatus = "active"
   ProjectStatusPaused   ProjectStatus = "paused"
   ProjectStatusCompleted ProjectStatus = "completed"
   ProjectStatusCancelled ProjectStatus = "cancelled"
)

type Project struct {
   ID          uint           `json:"id" gorm:"primaryKey"`
   Name        string         `json:"name" gorm:"not null"`
   Description string         `json:"description"`
   Status      ProjectStatus  `json:"status" gorm:"default:'active'"`
   StartDate   *time.Time     `json:"start_date"`
   EndDate     *time.Time     `json:"end_date"`
   OwnerID     uint           `json:"owner_id"`
   CreatedAt   time.Time      `json:"created_at"`
   UpdatedAt   time.Time      `json:"updated_at"`
   DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
   
   // Relationships
   Owner User   `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`
   Tasks []Task `json:"tasks,omitempty" gorm:"foreignKey:ProjectID"`
}
