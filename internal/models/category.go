package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID           string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID       string         `gorm:"type:uuid" json:"-"`
	FamilyID     *string        `gorm:"type:uuid" json:"familyId"`
	Name         string         `json:"name"`
	Icon         string         `json:"icon"` // icon key understood by the app, e.g. "food"
	Color        string         `json:"color"`
	MonthlyLimit float64        `json:"monthlyLimit"`
	IsIncome     bool           `json:"isIncome"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
