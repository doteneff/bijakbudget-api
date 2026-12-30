package services

import (
	"net/http"
	"strings"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
	"github.com/doteneff/bijakbudget-api/internal/utils"
)

const inviteLength = 8

type FamilyService struct{ users *repositories.UserRepository }

func NewFamilyService(users *repositories.UserRepository) *FamilyService {
	return &FamilyService{users}
}

// Get returns nil when the user is not in a family.
func (s *FamilyService) Get(user *models.User) (*models.Family, error) {
	if user.FamilyID == nil {
		return nil, nil
	}
	return s.users.FindFamily(*user.FamilyID)
}

func (s *FamilyService) Create(user *models.User, name string) (*models.Family, error) {
	if user.FamilyID != nil {
		return nil, fail(http.StatusConflict, "Kamu sudah tergabung dalam keluarga")
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 {
		return nil, invalid("Nama keluarga wajib diisi")
	}
	code, err := utils.RandomString(utils.Readable, inviteLength)
	if err != nil {
		return nil, err
	}
	family := &models.Family{Name: name, InviteCode: code}
	if err := s.users.CreateFamily(family, user.ID); err != nil {
		return nil, err
	}
	return s.users.FindFamily(family.ID)
}

// Join needs the invite code, so membership always has the consent of both sides.
func (s *FamilyService) Join(user *models.User, code string) (*models.Family, error) {
	if user.FamilyID != nil {
		return nil, fail(http.StatusConflict, "Keluar dari keluarga saat ini terlebih dahulu")
	}
	family, err := s.users.FindFamilyByCode(strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return nil, notFound(err, "Kode undangan")
	}
	if err := s.users.Update(user.ID, map[string]any{"family_id": family.ID, "role": "member"}); err != nil {
		return nil, err
	}
	return s.users.FindFamily(family.ID)
}

func (s *FamilyService) Leave(user *models.User) error {
	if user.FamilyID == nil {
		return invalid("Kamu belum tergabung dalam keluarga")
	}
	if err := s.users.RemoveFromFamily(user.ID, *user.FamilyID); err != nil {
		return err
	}
	// Rotate the code so someone who left cannot simply walk back in.
	return s.rotate(*user.FamilyID)
}

func (s *FamilyService) RemoveMember(user *models.User, memberID string) (*models.Family, error) {
	if err := requireHead(user); err != nil {
		return nil, err
	}
	if memberID == user.ID {
		return nil, invalid("Gunakan menu keluar keluarga")
	}
	member, err := s.users.FindByID(memberID)
	if err != nil {
		return nil, notFound(err, "Anggota")
	}
	if member.FamilyID == nil || *member.FamilyID != *user.FamilyID {
		return nil, fail(http.StatusNotFound, "Anggota tidak ditemukan")
	}
	if err := s.users.RemoveFromFamily(memberID, *user.FamilyID); err != nil {
		return nil, err
	}
	if err := s.rotate(*user.FamilyID); err != nil {
		return nil, err
	}
	return s.users.FindFamily(*user.FamilyID)
}

func (s *FamilyService) RotateCode(user *models.User) (*models.Family, error) {
	if err := requireHead(user); err != nil {
		return nil, err
	}
	if err := s.rotate(*user.FamilyID); err != nil {
		return nil, err
	}
	return s.users.FindFamily(*user.FamilyID)
}

func (s *FamilyService) rotate(familyID string) error {
	code, err := utils.RandomString(utils.Readable, inviteLength)
	if err != nil {
		return err
	}
	return s.users.SetInviteCode(familyID, code)
}

func requireHead(user *models.User) error {
	if user.FamilyID == nil || user.Role != "head" {
		return fail(http.StatusForbidden, "Hanya kepala keluarga yang bisa melakukan ini")
	}
	return nil
}
