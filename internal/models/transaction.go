package models

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	ID         string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Title      string         `json:"title"`
	Amount     float64        `json:"amount"`
	Type       string         `json:"type"` // 'income' or 'expense'
	CategoryID string         `gorm:"type:uuid" json:"categoryId"`
	Category   *Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	AssetID    *string        `gorm:"type:uuid" json:"assetId"` // wallet it was paid from or received in
	Asset      *Asset         `gorm:"foreignKey:AssetID" json:"asset,omitempty"`
	Date       Date           `gorm:"type:date" json:"date"`
	Note       *string        `json:"note"`
	Receipt    *string        `json:"receipt"` // storage key of the photo, fetched through the API
	MemberID   string         `gorm:"type:uuid" json:"memberId"`
	Member     *Member        `gorm:"foreignKey:MemberID" json:"member,omitempty"`
	FamilyID   *string        `gorm:"type:uuid" json:"familyId"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}
