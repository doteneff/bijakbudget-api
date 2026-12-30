package repositories

import (
	"errors"
	"time"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"gorm.io/gorm"
)

// FinanceRepository stores monthly budgets, assets and bills.
type FinanceRepository struct{ db *gorm.DB }

func NewFinanceRepository(db *gorm.DB) *FinanceRepository { return &FinanceRepository{db} }

// Budget returns the month's budget, or else the latest earlier one. It is nil, nil without either.
func (r *FinanceRepository) Budget(book models.Book, month string) (*models.Budget, error) {
	var b models.Budget
	err := r.db.Scopes(book.Scope("user_id")).Where("month <= ?", month).Order("month DESC").Take(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &b, err
}

func (r *FinanceRepository) SetBudget(book models.Book, month string, amount float64) error {
	target := "(user_id, month) WHERE family_id IS NULL"
	if book.FamilyID != nil {
		target = "(family_id, month) WHERE family_id IS NOT NULL"
	}
	return r.db.Exec(`INSERT INTO budgets (user_id, family_id, month, amount) VALUES (?, ?, ?, ?)
		ON CONFLICT `+target+` DO UPDATE SET amount = EXCLUDED.amount, updated_at = CURRENT_TIMESTAMP`,
		book.UserID, book.FamilyID, month, amount).Error
}

func (r *FinanceRepository) Assets(book models.Book) ([]models.Asset, error) {
	list := []models.Asset{}
	return list, r.db.Scopes(book.Scope("user_id")).Order("value DESC").Find(&list).Error
}

func (r *FinanceRepository) Asset(book models.Book, id string) (*models.Asset, error) {
	var a models.Asset
	return &a, r.db.Scopes(book.Scope("user_id")).First(&a, "id = ?", id).Error
}

func (r *FinanceRepository) CreateAsset(a *models.Asset) error { return r.db.Create(a).Error }

// SaveAsset writes the balance only when asked, so renaming a wallet cannot undo a payment made meanwhile.
func (r *FinanceRepository) SaveAsset(a *models.Asset, withValue bool) error {
	columns := []string{"name", "type", "note", "updated_at"}
	if withValue {
		columns = append(columns, "value")
	}
	return r.db.Model(a).Select(columns).Updates(a).Error
}

func (r *FinanceRepository) DeleteAsset(a *models.Asset) error { return r.db.Delete(a).Error }

func (r *FinanceRepository) Bills(book models.Book) ([]models.Bill, error) {
	list := []models.Bill{}
	return list, r.withCategory(book).Order("next_due, name").Find(&list).Error
}

func (r *FinanceRepository) Bill(book models.Book, id string) (*models.Bill, error) {
	var b models.Bill
	return &b, r.withCategory(book).First(&b, "id = ?", id).Error
}

func (r *FinanceRepository) withCategory(book models.Book) *gorm.DB {
	return r.db.Scopes(book.Scope("user_id")).
		Preload("Category", func(db *gorm.DB) *gorm.DB { return db.Unscoped() })
}

func (r *FinanceRepository) CreateBill(b *models.Bill) error {
	return r.db.Omit("Category").Create(b).Error
}

func (r *FinanceRepository) UpdateBill(b *models.Bill) error {
	return r.db.Model(b).Select("name", "amount", "category_id", "asset_id", "frequency", "next_due", "due_day",
		"payments_left", "updated_at").Updates(b).Error
}

func (r *FinanceRepository) DeleteBill(b *models.Bill) error {
	return r.db.Delete(&models.Bill{}, "id = ?", b.ID).Error
}

// PayBill records the payment and moves the bill to its next due date, or ends it after the last
// installment. It reports false, changing nothing, if that due date was already paid.
func (r *FinanceRepository) PayBill(b *models.Bill, t *models.Transaction) (bool, error) {
	paid := false
	err := r.db.Transaction(func(tx *gorm.DB) error {
		next := map[string]any{"next_due": b.Following()}
		if b.PaymentsLeft != nil {
			next["payments_left"] = *b.PaymentsLeft - 1
			if *b.PaymentsLeft <= 1 {
				next["deleted_at"] = time.Now()
			}
		}
		res := tx.Model(&models.Bill{}).Where("id = ? AND next_due = ?", b.ID, b.NextDue).Updates(next)
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		paid = true
		return createTransaction(tx, t)
	})
	return paid && err == nil, err
}
