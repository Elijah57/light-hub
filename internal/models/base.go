package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseModel struct {
	// ID        uuid.UUID      `json:"-" gorm:"type:uuid;primarykey;not null;default:uuid_generate_v4()"`
	CreatedAt time.Time      `json:"-" gorm:"not null;autoCreateTime"`
	UpdatedAt time.Time      `json:"-" gorm:"not null;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index;column:deleted_at"` // soft delete

}
