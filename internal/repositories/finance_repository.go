package repositories

import (
	"errors"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"gorm.io/gorm"
)

// FinanceRepository stores monthly budgets and assets.
type FinanceRepository struct{ db *gorm.DB }

func NewFinanceRepository(db *gorm.DB) *FinanceRepository { return &FinanceRepository{db} }

// Budget returns nil, nil when the month has no budget yet.
func (r *FinanceRepository) Budget(book models.Book, month string) (*models.Budget, error) {
	var b models.Budget
	err := r.db.Scopes(book.Scope("user_id")).First(&b, "month = ?", month).Error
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
func (r *FinanceRepository) SaveAsset(a *models.Asset) error   { return r.db.Save(a).Error }
func (r *FinanceRepository) DeleteAsset(a *models.Asset) error { return r.db.Delete(a).Error }
