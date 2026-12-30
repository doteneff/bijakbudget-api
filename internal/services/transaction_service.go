package services

import (
	"strings"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
)

type TransactionService struct {
	repo       *repositories.TransactionRepository
	categories *repositories.CategoryRepository
	finance    *repositories.FinanceRepository
}

func NewTransactionService(repo *repositories.TransactionRepository, categories *repositories.CategoryRepository, finance *repositories.FinanceRepository) *TransactionService {
	return &TransactionService{repo, categories, finance}
}

type TransactionInput struct {
	Title      string      `json:"title"` // defaults to the category name
	Amount     float64     `json:"amount"`
	Type       string      `json:"type"`
	CategoryID string      `json:"categoryId"`
	AssetID    *string     `json:"assetId"` // wallet whose balance follows this transaction, if any
	Date       models.Date `json:"date"`
	Note       *string     `json:"note"`
}

// apply validates the input against the book and copies it onto t.
func (s *TransactionService) apply(book models.Book, in TransactionInput, t *models.Transaction) error {
	if !(in.Amount > 0 && in.Amount <= maxAmount) {
		return invalid("Jumlah harus lebih dari 0")
	}
	if in.Type != "income" && in.Type != "expense" {
		return invalid("Jenis transaksi tidak valid")
	}
	if in.Date.IsZero() {
		return invalid("Tanggal wajib diisi")
	}
	// A transaction may keep a category that has since been deleted, but not move into one.
	category := t.Category
	if category == nil || in.CategoryID != t.CategoryID {
		found, err := s.categories.Find(book, in.CategoryID)
		if err != nil {
			return invalid("Kategori tidak ditemukan")
		}
		category = found
	}
	if category.IsIncome != (in.Type == "income") {
		return invalid("Kategori tidak sesuai dengan jenis transaksi")
	}
	// The same goes for its wallet.
	if in.AssetID != nil && (t.AssetID == nil || *in.AssetID != *t.AssetID) {
		if err := checkWallet(s.finance, book, *in.AssetID); err != nil {
			return err
		}
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		title = category.Name
	}
	if len(title) > 200 || (in.Note != nil && len(*in.Note) > 1000) {
		return invalid("Judul atau catatan terlalu panjang")
	}
	t.Title, t.Amount, t.Type, t.CategoryID, t.AssetID = title, in.Amount, in.Type, in.CategoryID, in.AssetID
	t.Date, t.Note = in.Date, in.Note
	return nil
}

func (s *TransactionService) List(book models.Book, from, to models.Date) ([]models.Transaction, error) {
	return s.repo.List(book, from, to)
}

func (s *TransactionService) Get(book models.Book, id string) (*models.Transaction, error) {
	t, err := s.repo.Find(book, id)
	return t, notFound(err, "Transaksi")
}

func (s *TransactionService) Create(book models.Book, in TransactionInput) (*models.Transaction, error) {
	t := &models.Transaction{MemberID: book.UserID, FamilyID: book.FamilyID}
	if err := s.apply(book, in, t); err != nil {
		return nil, err
	}
	if err := s.repo.Create(t); err != nil {
		return nil, err
	}
	return s.Get(book, t.ID)
}

// Update keeps the original author, also when a family member edits someone else's entry.
func (s *TransactionService) Update(book models.Book, id string, in TransactionInput) (*models.Transaction, error) {
	t, err := s.Get(book, id)
	if err != nil {
		return nil, err
	}
	if err := s.apply(book, in, t); err != nil {
		return nil, err
	}
	if err := s.repo.Save(t); err != nil {
		return nil, err
	}
	return s.Get(book, id)
}

// SetReceipt attaches a stored photo, or detaches it when key is nil. It returns the key it replaced.
func (s *TransactionService) SetReceipt(book models.Book, id string, key *string) (*models.Transaction, *string, error) {
	t, err := s.Get(book, id)
	if err != nil {
		return nil, nil, err
	}
	old := t.Receipt
	if err := s.repo.SetReceipt(t, key); err != nil {
		return nil, nil, err
	}
	t.Receipt = key
	return t, old, nil
}

// Delete returns the deleted entry so its photo can be removed too.
func (s *TransactionService) Delete(book models.Book, id string) (*models.Transaction, error) {
	t, err := s.Get(book, id)
	if err != nil {
		return nil, err
	}
	return t, s.repo.Delete(t)
}
