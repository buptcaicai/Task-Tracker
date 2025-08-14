package models

import (
   "time"

   "gorm.io/gorm"
)

type TaskStatus string

const (
   TaskStatusTodo       TaskStatus = "todo"
   TaskStatusInProgress TaskStatus = "in_progress"
   TaskStatusDone       TaskStatus = "done"
   TaskStatusCancelled  TaskStatus = "cancelled"
)

type TaskPriority string

const (
   TaskPriorityLow    TaskPriority = "low"
   TaskPriorityMedium TaskPriority = "medium"
   TaskPriorityHigh   TaskPriority = "high"
   TaskPriorityUrgent TaskPriority = "urgent"
)

type Task struct {
   ID          uint           `json:"id" gorm:"primaryKey"`
   Title       string         `json:"title" gorm:"not null"`
   Description string         `json:"description"`
   Status      TaskStatus     `json:"status" gorm:"default:'todo'"`
   Priority    TaskPriority   `json:"priority" gorm:"default:'medium'"`
   DueDate     *time.Time     `json:"due_date"`
   AssignedTo  uint           `json:"assigned_to"`
   ProjectID   uint           `json:"project_id"`
   CreatedBy   uint           `json:"created_by"`
   CreatedAt   time.Time      `json:"created_at"`
   UpdatedAt   time.Time      `json:"updated_at"`
   DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
   
   // Relationships
   AssignedUser User    `json:"assigned_user,omitempty" gorm:"foreignKey:AssignedTo"`
   Project      Project `json:"project,omitempty" gorm:"foreignKey:ProjectID"`
   Creator      User    `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
}
