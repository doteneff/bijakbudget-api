package repositories

import (
	"slices"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TransactionRepository struct{ db *gorm.DB }

func NewTransactionRepository(db *gorm.DB) *TransactionRepository { return &TransactionRepository{db} }

// withContext loads the category and wallet (even if since deleted) and who recorded the entry.
func (r *TransactionRepository) withContext(book models.Book) *gorm.DB {
	unscoped := func(db *gorm.DB) *gorm.DB { return db.Unscoped() }
	return r.db.Scopes(book.Scope("member_id")).
		Preload("Category", unscoped).
		Preload("Asset", unscoped).
		Preload("Member")
}

func (r *TransactionRepository) List(book models.Book, from, to models.Date) ([]models.Transaction, error) {
	list := []models.Transaction{}
	err := r.withContext(book).Where("date BETWEEN ? AND ?", from, to).
		Order("date DESC, created_at DESC").Find(&list).Error
	return list, err
}

func (r *TransactionRepository) Find(book models.Book, id string) (*models.Transaction, error) {
	var t models.Transaction
	return &t, r.withContext(book).First(&t, "id = ?", id).Error
}

// Create, Save and Delete also move the balance of the wallet that was used.
func (r *TransactionRepository) Create(t *models.Transaction) error {
	return r.db.Transaction(func(tx *gorm.DB) error { return createTransaction(tx, t) })
}

func createTransaction(tx *gorm.DB, t *models.Transaction) error {
	if err := tx.Omit("Category", "Asset", "Member").Create(t).Error; err != nil {
		return err
	}
	return moveBalances(tx, nil, t)
}

// Save leaves the receipt alone: only SetReceipt changes it.
func (r *TransactionRepository) Save(t *models.Transaction) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		old, err := lockTransaction(tx, t.ID)
		if err != nil {
			return err
		}
		if err := tx.Omit("Category", "Asset", "Member", "Receipt").Save(t).Error; err != nil {
			return err
		}
		return moveBalances(tx, old, t)
	})
}

// lockTransaction reads the stored row and holds it, so parallel edits cannot count a payment twice.
func lockTransaction(tx *gorm.DB, id string) (*models.Transaction, error) {
	var t models.Transaction
	return &t, tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, "id = ?", id).Error
}

// moveBalances takes back what old did to its wallet and applies what next does to its own.
func moveBalances(tx *gorm.DB, old, next *models.Transaction) error {
	change := map[string]float64{}
	add := func(t *models.Transaction, sign float64) {
		if t == nil || t.AssetID == nil {
			return
		}
		if t.Type == "expense" {
			sign = -sign
		}
		change[*t.AssetID] += sign * t.Amount
	}
	add(old, -1)
	add(next, 1)
	ids := make([]string, 0, len(change))
	for id := range change {
		ids = append(ids, id)
	}
	slices.Sort(ids) // a fixed order, so two transfers between the same wallets cannot deadlock
	for _, id := range ids {
		if change[id] == 0 {
			continue
		}
		err := tx.Unscoped().Model(&models.Asset{}).Where("id = ?", id).
			Update("value", gorm.Expr("value + ?", change[id])).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *TransactionRepository) SetReceipt(t *models.Transaction, key *string) error {
	return r.db.Model(&models.Transaction{}).Where("id = ?", t.ID).Update("receipt", key).Error
}

func (r *TransactionRepository) Delete(t *models.Transaction) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		old, err := lockTransaction(tx, t.ID)
		if err != nil {
			return err
		}
		if err := tx.Delete(&models.Transaction{}, "id = ?", t.ID).Error; err != nil {
			return err
		}
		return moveBalances(tx, old, nil)
	})
}

type Totals struct {
	DaySpent, DayIncome, SpentToDate, MonthSpent, MonthIncome float64
}

func (r *TransactionRepository) Totals(book models.Book, first, last, day models.Date) (Totals, error) {
	var t Totals
	err := r.db.Model(&models.Transaction{}).Scopes(book.Scope("member_id")).
		Where("date BETWEEN ? AND ?", first, last).
		Select(`COALESCE(SUM(amount) FILTER (WHERE type = 'expense' AND date = ?), 0) AS day_spent,
			COALESCE(SUM(amount) FILTER (WHERE type = 'income' AND date = ?), 0) AS day_income,
			COALESCE(SUM(amount) FILTER (WHERE type = 'expense' AND date <= ?), 0) AS spent_to_date,
			COALESCE(SUM(amount) FILTER (WHERE type = 'expense'), 0) AS month_spent,
			COALESCE(SUM(amount) FILTER (WHERE type = 'income'), 0) AS month_income`, day, day, day).
		Scan(&t).Error
	return t, err
}

func (r *TransactionRepository) SpendingByCategory(book models.Book, first, last models.Date) ([]models.CategorySpending, error) {
	list := []models.CategorySpending{}
	err := r.db.Model(&models.Transaction{}).Scopes(book.Scope("member_id")).
		Where("type = 'expense' AND date BETWEEN ? AND ?", first, last).
		Select("category_id, SUM(amount) AS spent").Group("category_id").Order("spent DESC").Scan(&list).Error
	return list, err
}
