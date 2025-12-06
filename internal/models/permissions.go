package models

import (
	"time"
)

type Permission struct {
	ID          string    `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Service     string    `gorm:"column:service"` // "chat", "user", "auth"
	Action      string    `gorm:"column:action"`  // "create", "delete"
	Description string    `json:"description" gorm:"column:description"`
	CreatedBy   string    `json:"created_by" gorm:"column:created_by"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;"`
	UpdatedBy   string    `json:"updated_by" gorm:"column:updated_by"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at;"`
	Status      int       `json:"status" gorm:"column:status;not null;default:0"` // -1=deleted, 0=inactive, 1=active
}
