package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role string

const (
	RoleUser  Role = "USER"
	RoleAdmin Role = "ADMIN"
)

type User struct {
	ID              uuid.UUID `gorm:"type:uuid;primary_key"`
	Name            string    `gorm:"size:100;not null"`
	Email           string    `gorm:"size:255;uniqueIndex;not_null"`
	PasswordHash    *string   `gorm:"type:text"`
	AvatarURL       *string   `gorm:"type:text"`
	Role            string    `gorm:"size:20;default:USER"`
	EmailVerifiedAt time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt `gorm:"index"`
}
