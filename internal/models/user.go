package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID            string  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Username      *string `json:"username"`
	Phone         *string `json:"phone"`
	AvatarURL     *string `gorm:"column:avatar_url" json:"avatarUrl"`
	AvatarColor   int     `json:"avatarColor"`
	Provider      string  `json:"provider"` // 'local', 'google', 'yahoo' or 'email'
	Role          string  `json:"role"`     // 'head' or 'member'
	FamilyID      *string `gorm:"type:uuid" json:"familyId"`
	EmailVerified bool    `json:"emailVerified"`
	TOTPEnabled   bool    `gorm:"column:totp_enabled" json:"totpEnabled"`

	Password       string     `json:"-"`
	TOTPSecret     *string    `gorm:"column:totp_secret" json:"-"`
	TOTPLastStep   int64      `gorm:"column:totp_last_step" json:"-"`
	RecoveryCodes  *string    `json:"-"` // comma-separated SHA-256 hashes
	FailedAttempts int        `json:"-"`
	LockedUntil    *time.Time `json:"-"`
	TokenVersion   int        `json:"-"`

	HasPassword bool `gorm:"-" json:"hasPassword"`

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// AfterFind and AfterCreate keep the derived HasPassword flag in sync.
func (u *User) AfterFind(*gorm.DB) error   { u.HasPassword = u.Password != ""; return nil }
func (u *User) AfterCreate(*gorm.DB) error { u.HasPassword = u.Password != ""; return nil }

// AuthResponse carries either a session (Token and User) or a pending 2FA challenge.
type AuthResponse struct {
	Token       string `json:"token,omitempty"`
	User        *User  `json:"user,omitempty"`
	MFARequired bool   `json:"mfaRequired,omitempty"`
	MFAToken    string `json:"mfaToken,omitempty"`
}

// Member is what family members can see about each other.
type Member struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	AvatarURL   *string `gorm:"column:avatar_url" json:"avatarUrl"`
	AvatarColor int     `json:"avatarColor"`
	Role        string  `json:"role"`
}

func (Member) TableName() string { return "users" }

type Family struct {
	ID         string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Name       string    `json:"name"`
	InviteCode string    `json:"inviteCode"`
	CreatedAt  time.Time `json:"createdAt"`
	Members    []Member  `gorm:"-" json:"members"`
}

type EmailOTP struct {
	Email     string `gorm:"primaryKey"`
	CodeHash  string
	ExpiresAt time.Time
	SentAt    time.Time
	Attempts  int
}

func (EmailOTP) TableName() string { return "email_otps" }
