package models

import (
	"time"

	"gorm.io/gorm"
)

type Budget struct {
	ID        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    string    `gorm:"type:uuid" json:"-"`
	FamilyID  *string   `gorm:"type:uuid" json:"familyId"`
	Month     string    `json:"month"` // YYYY-MM
	Amount    float64   `json:"amount"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Asset struct {
	ID        string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    string         `gorm:"type:uuid" json:"-"`
	FamilyID  *string        `gorm:"type:uuid" json:"familyId"`
	Name      string         `json:"name"`
	Type      string         `json:"type"`
	Value     float64        `json:"value"`
	Note      *string        `json:"note"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type CategorySpending struct {
	CategoryID string  `json:"categoryId"`
	Spent      float64 `json:"spent"`
}

// Summary describes a book as seen from one date.
type Summary struct {
	Date   Date     `json:"date"`
	Month  string   `json:"month"`
	Budget *float64 `json:"budget"` // nil until the month's budget is entered

	DaySpent    float64  `json:"daySpent"`
	DayIncome   float64  `json:"dayIncome"`
	SpentToDate float64  `json:"spentToDate"` // 1st of the month through Date
	LeftAtDate  *float64 `json:"leftAtDate"`

	MonthSpent  float64  `json:"monthSpent"`
	MonthIncome float64  `json:"monthIncome"`
	MonthLeft   *float64 `json:"monthLeft"`

	Categories   []CategorySpending `json:"categories"`
	Transactions []Transaction      `json:"transactions"` // on Date only
}
