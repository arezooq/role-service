package models

import (
	"time"
)

type RolePermission struct {
	ID           string     `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	RoleId       string     `json:"role_id" gorm:"column:role_id;index"`
	PermissionId string     `json:"permission_id" gorm:"column:permission_id;index"`
	Role         Role       `gorm:"foreignKey:RoleId"`
	Permission   Permission `gorm:"foreignKey:PermissionId"`
	CreatedBy    string     `json:"created_by" gorm:"column:created_by"`
	CreatedAt    time.Time  `json:"created_at" gorm:"column:created_at;"`
	UpdatedBy    string     `json:"updated_by" gorm:"column:updated_by"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"column:updated_at;"`
}

type RoleWithPermission struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Permission  []Permission `json:"permission"`
}
