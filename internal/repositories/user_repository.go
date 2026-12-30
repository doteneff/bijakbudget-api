package repositories

import (
	"strings"
	"time"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository { return &UserRepository{db} }

func (r *UserRepository) Create(u *models.User) error { return r.db.Create(u).Error }

func (r *UserRepository) FindByID(id string) (*models.User, error) {
	var u models.User
	return &u, r.db.First(&u, "id = ?", id).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var u models.User
	return &u, r.db.First(&u, "LOWER(email) = ?", strings.ToLower(email)).Error
}

func (r *UserRepository) Update(id string, fields map[string]any) error {
	return r.db.Model(&models.User{}).Where("id = ?", id).Updates(fields).Error
}

// RecordFailure counts a bad password or 2FA code and locks the account after max tries.
func (r *UserRepository) RecordFailure(id string, max int, lockFor time.Duration) error {
	return r.db.Exec(`UPDATE users SET
		locked_until = CASE WHEN failed_attempts + 1 >= ? THEN ?::timestamptz ELSE locked_until END,
		failed_attempts = CASE WHEN failed_attempts + 1 >= ? THEN 0 ELSE failed_attempts + 1 END
		WHERE id = ?`, max, time.Now().Add(lockFor), max, id).Error
}

// UseTOTPStep marks a time step as spent. It reports false if another request already used it.
func (r *UserRepository) UseTOTPStep(id string, step int64) (bool, error) {
	res := r.db.Model(&models.User{}).Where("id = ? AND totp_last_step < ?", id, step).Update("totp_last_step", step)
	return res.RowsAffected == 1, res.Error
}

func (r *UserRepository) ReplaceRecoveryCodes(id, old, next string) (bool, error) {
	res := r.db.Model(&models.User{}).Where("id = ? AND recovery_codes = ?", id, old).Update("recovery_codes", next)
	return res.RowsAffected == 1, res.Error
}

func (r *UserRepository) FindOTP(email string) (*models.EmailOTP, error) {
	var o models.EmailOTP
	return &o, r.db.First(&o, "email = ?", email).Error
}

func (r *UserRepository) SaveOTP(o *models.EmailOTP) error {
	return r.db.Clauses(clause.OnConflict{UpdateAll: true}).Create(o).Error
}

// SpendOTPAttempt counts a guess before it is checked, so parallel guesses cannot exceed max.
func (r *UserRepository) SpendOTPAttempt(email string, max int) (bool, error) {
	res := r.db.Model(&models.EmailOTP{}).Where("email = ? AND attempts < ?", email, max).
		Update("attempts", gorm.Expr("attempts + 1"))
	return res.RowsAffected == 1, res.Error
}

func (r *UserRepository) DeleteOTP(email string) (bool, error) {
	res := r.db.Delete(&models.EmailOTP{}, "email = ?", email)
	return res.RowsAffected == 1, res.Error
}

func (r *UserRepository) FindFamily(id string) (*models.Family, error) {
	var f models.Family
	if err := r.db.First(&f, "id = ?", id).Error; err != nil {
		return nil, err
	}
	err := r.db.Where("family_id = ? AND deleted_at IS NULL", id).Order("role, name").Find(&f.Members).Error
	return &f, err
}

func (r *UserRepository) FindFamilyByCode(code string) (*models.Family, error) {
	var f models.Family
	return &f, r.db.First(&f, "invite_code = ?", code).Error
}

func (r *UserRepository) SetInviteCode(familyID, code string) error {
	return r.db.Model(&models.Family{}).Where("id = ?", familyID).Update("invite_code", code).Error
}

func (r *UserRepository) CreateFamily(f *models.Family, headID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(f).Error; err != nil {
			return err
		}
		return tx.Model(&models.User{}).Where("id = ?", headID).
			Updates(map[string]any{"family_id": f.ID, "role": "head"}).Error
	})
}

// RemoveFromFamily detaches a member. If the head leaves, the longest-standing member takes over.
// The family and its records are kept even when empty, so nothing is destroyed by leaving.
func (r *UserRepository) RemoveFromFamily(userID, familyID string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT id FROM families WHERE id = ? FOR UPDATE", familyID).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.User{}).Where("id = ? AND family_id = ?", userID, familyID).
			Updates(map[string]any{"family_id": nil, "role": "member"}).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE users SET role = 'head' WHERE id = (
				SELECT id FROM users WHERE family_id = ? AND deleted_at IS NULL ORDER BY created_at LIMIT 1
			) AND NOT EXISTS (SELECT 1 FROM users WHERE family_id = ? AND role = 'head' AND deleted_at IS NULL)`,
			familyID, familyID).Error
	})
}
