package models

import "gorm.io/gorm"

// Book is the ledger a request works on: the caller's personal one, or their family's.
type Book struct {
	UserID   string
	FamilyID *string // nil means personal
}

// Scope limits a query to the book. ownerColumn is the column naming the row's creator.
func (b Book) Scope(ownerColumn string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if b.FamilyID != nil {
			return db.Where("family_id = ?", *b.FamilyID)
		}
		return db.Where(ownerColumn+" = ? AND family_id IS NULL", b.UserID)
	}
}
