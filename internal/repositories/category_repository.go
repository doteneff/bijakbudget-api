package repositories

import (
	"github.com/doteneff/bijakbudget-api/internal/models"
	"gorm.io/gorm"
)

type CategoryRepository struct{ db *gorm.DB }

func NewCategoryRepository(db *gorm.DB) *CategoryRepository { return &CategoryRepository{db} }

// List returns the book's categories, creating the defaults the first time a book is opened.
func (r *CategoryRepository) List(book models.Book, defaults []models.Category) ([]models.Category, error) {
	var list []models.Category
	err := r.db.Transaction(func(tx *gorm.DB) error {
		key := book.UserID
		if book.FamilyID != nil {
			key = *book.FamilyID
		}
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", key).Error; err != nil {
			return err
		}
		var everHad int64
		if err := tx.Unscoped().Model(&models.Category{}).Scopes(book.Scope("user_id")).Count(&everHad).Error; err != nil {
			return err
		}
		if everHad == 0 {
			if err := tx.Create(&defaults).Error; err != nil {
				return err
			}
		}
		return tx.Scopes(book.Scope("user_id")).Order("is_income, name").Find(&list).Error
	})
	return list, err
}

func (r *CategoryRepository) Find(book models.Book, id string) (*models.Category, error) {
	var c models.Category
	return &c, r.db.Scopes(book.Scope("user_id")).First(&c, "id = ?", id).Error
}

func (r *CategoryRepository) Create(c *models.Category) error { return r.db.Create(c).Error }
func (r *CategoryRepository) Save(c *models.Category) error   { return r.db.Save(c).Error }
func (r *CategoryRepository) Delete(c *models.Category) error { return r.db.Delete(c).Error }
