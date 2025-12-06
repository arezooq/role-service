package models

import (
	"time"
)

type Role struct {
	ID          string    `json:"id" gorm:"column:id;type:uuid;default:gen_random_uuid();primaryKey"`
	Name        string    `json:"name" gorm:"column:name;uniqueIndex;not null"`
	Description string    `json:"description" gorm:"column:description"`
	CreatedBy   string    `json:"created_by" gorm:"column:created_by"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;"`
	UpdatedBy   string    `json:"updated_by" gorm:"column:updated_by"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"column:updated_at;"`
	Status      int64     `json:"status" gorm:"column:status;not null;default:0"` // -1=deleted, 0=inactive, 1=active
	Permissions []Permission `gorm:"many2many:role_permissions;joinForeignKey:RoleId;JoinReferences:PermissionId"`
}
