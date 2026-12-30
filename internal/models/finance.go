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

// Bill repeats until PaymentsLeft runs out. Paying it records a transaction and moves NextDue on.
type Bill struct {
	ID           string         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID       string         `gorm:"type:uuid" json:"-"`
	FamilyID     *string        `gorm:"type:uuid" json:"familyId"`
	Name         string         `json:"name"`
	Amount       float64        `json:"amount"`
	CategoryID   string         `gorm:"type:uuid" json:"categoryId"`
	Category     *Category      `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	AssetID      *string        `gorm:"type:uuid" json:"assetId"`
	Frequency    string         `json:"frequency"` // 'weekly', 'monthly' or 'yearly'
	NextDue      Date           `gorm:"type:date" json:"nextDue"`
	DueDay       int            `json:"-"`
	PaymentsLeft *int           `json:"paymentsLeft"`          // null repeats forever
	FollowingDue *Date          `gorm:"-" json:"followingDue"` // due date after NextDue, null for the last installment
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (b *Bill) AfterFind(*gorm.DB) error {
	if b.PaymentsLeft == nil || *b.PaymentsLeft > 1 {
		following := b.Following()
		b.FollowingDue = &following
	}
	return nil
}

// Following is the due date after NextDue. A bill due on the 31st falls on the last day of shorter months.
func (b Bill) Following() Date {
	if b.Frequency == "weekly" {
		return Date{b.NextDue.AddDate(0, 0, 7)}
	}
	months := 1
	if b.Frequency == "yearly" {
		months = 12
	}
	first := time.Date(b.NextDue.Year(), b.NextDue.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1).Day()
	return Date{first.AddDate(0, 0, min(b.DueDay, last)-1)}
}

type CategorySpending struct {
	CategoryID string  `json:"categoryId"`
	Spent      float64 `json:"spent"`
}

// Summary describes a book as seen from one date.
type Summary struct {
	Date   Date     `json:"date"`
	Month  string   `json:"month"`
	Budget *float64 `json:"budget"` // nil until a budget is entered for this month or an earlier one
	// BudgetMonth is the month Budget was entered for; an earlier one means it was carried over.
	BudgetMonth *string `json:"budgetMonth"`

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
