package services

import (
	"regexp"
	"strings"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
)

const maxAmount = 1e13

var colorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

type CategoryService struct {
	repo *repositories.CategoryRepository
}

func NewCategoryService(repo *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{repo}
}

type CategoryInput struct {
	Name         string  `json:"name"`
	Icon         string  `json:"icon"`
	Color        string  `json:"color"`
	MonthlyLimit float64 `json:"monthlyLimit"`
	IsIncome     bool    `json:"isIncome"`
}

func (in CategoryInput) apply(c *models.Category) error {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return invalid("Nama kategori wajib diisi")
	}
	if in.MonthlyLimit < 0 || in.MonthlyLimit > maxAmount {
		return invalid("Batas bulanan tidak valid")
	}
	if len(in.Icon) > 100 || (in.Color != "" && !colorPattern.MatchString(in.Color)) {
		return invalid("Ikon atau warna tidak valid")
	}
	c.Name, c.Icon, c.Color, c.MonthlyLimit = name, in.Icon, in.Color, in.MonthlyLimit
	return nil
}

func defaultCategories(book models.Book) []models.Category {
	list := []models.Category{
		{Name: "Makan & minum", Icon: "food"},
		{Name: "Transportasi", Icon: "transport"},
		{Name: "Tagihan", Icon: "bills"},
		{Name: "Belanja", Icon: "shopping"},
		{Name: "Kesehatan", Icon: "health"},
		{Name: "Hiburan", Icon: "fun"},
		{Name: "Lainnya", Icon: "other"},
		{Name: "Gaji", Icon: "salary", IsIncome: true},
		{Name: "Pemasukan lain", Icon: "other", IsIncome: true},
	}
	for i := range list {
		list[i].UserID, list[i].FamilyID = book.UserID, book.FamilyID
	}
	return list
}

func (s *CategoryService) List(book models.Book) ([]models.Category, error) {
	return s.repo.List(book, defaultCategories(book))
}

func (s *CategoryService) Create(book models.Book, in CategoryInput) (*models.Category, error) {
	c := &models.Category{UserID: book.UserID, FamilyID: book.FamilyID, IsIncome: in.IsIncome}
	if err := in.apply(c); err != nil {
		return nil, err
	}
	return c, s.repo.Create(c)
}

// Update leaves IsIncome alone: flipping it would contradict existing transactions.
func (s *CategoryService) Update(book models.Book, id string, in CategoryInput) (*models.Category, error) {
	c, err := s.repo.Find(book, id)
	if err != nil {
		return nil, notFound(err, "Kategori")
	}
	if err := in.apply(c); err != nil {
		return nil, err
	}
	return c, s.repo.Save(c)
}

func (s *CategoryService) Delete(book models.Book, id string) error {
	c, err := s.repo.Find(book, id)
	if err != nil {
		return notFound(err, "Kategori")
	}
	return s.repo.Delete(c)
}
