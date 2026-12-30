package services

import (
	"net/http"
	"slices"
	"strings"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
)

var billFrequencies = []string{"weekly", "monthly", "yearly"}

// BillService covers recurring bills, subscriptions and installments.
type BillService struct {
	repo         *repositories.FinanceRepository
	categories   *repositories.CategoryRepository
	transactions *TransactionService
}

func NewBillService(repo *repositories.FinanceRepository, categories *repositories.CategoryRepository, transactions *TransactionService) *BillService {
	return &BillService{repo, categories, transactions}
}

type BillInput struct {
	Name         string      `json:"name"`
	Amount       float64     `json:"amount"`
	CategoryID   string      `json:"categoryId"`
	AssetID      *string     `json:"assetId"`
	Frequency    string      `json:"frequency"`
	NextDue      models.Date `json:"nextDue"`
	PaymentsLeft *int        `json:"paymentsLeft"`
}

func (s *BillService) apply(book models.Book, in BillInput, b *models.Bill) error {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return invalid("Nama tagihan wajib diisi")
	}
	if !(in.Amount > 0 && in.Amount <= maxAmount) {
		return invalid("Jumlah harus lebih dari 0")
	}
	if !slices.Contains(billFrequencies, in.Frequency) {
		return invalid("Jadwal tagihan tidak valid")
	}
	if in.NextDue.IsZero() {
		return invalid("Tanggal jatuh tempo wajib diisi")
	}
	if in.PaymentsLeft != nil && (*in.PaymentsLeft < 1 || *in.PaymentsLeft > 999) {
		return invalid("Sisa cicilan harus 1 sampai 999")
	}
	if in.CategoryID != b.CategoryID {
		category, err := s.categories.Find(book, in.CategoryID)
		if err != nil || category.IsIncome {
			return invalid("Kategori tidak ditemukan")
		}
	}
	if in.AssetID != nil && (b.AssetID == nil || *in.AssetID != *b.AssetID) {
		if err := checkWallet(s.repo, book, *in.AssetID); err != nil {
			return err
		}
	}
	// An untouched date keeps its day: a bill due on the 31st may be showing the 28th.
	if b.DueDay == 0 || !in.NextDue.Equal(b.NextDue.Time) {
		b.DueDay = in.NextDue.Day()
	}
	b.Name, b.Amount, b.CategoryID, b.AssetID = name, in.Amount, in.CategoryID, in.AssetID
	b.Frequency, b.NextDue, b.PaymentsLeft = in.Frequency, in.NextDue, in.PaymentsLeft
	return nil
}

func (s *BillService) List(book models.Book) ([]models.Bill, error) { return s.repo.Bills(book) }

func (s *BillService) Get(book models.Book, id string) (*models.Bill, error) {
	b, err := s.repo.Bill(book, id)
	return b, notFound(err, "Tagihan")
}

func (s *BillService) Create(book models.Book, in BillInput) (*models.Bill, error) {
	b := &models.Bill{UserID: book.UserID, FamilyID: book.FamilyID}
	if err := s.apply(book, in, b); err != nil {
		return nil, err
	}
	if err := s.repo.CreateBill(b); err != nil {
		return nil, err
	}
	return s.Get(book, b.ID)
}

func (s *BillService) Update(book models.Book, id string, in BillInput) (*models.Bill, error) {
	b, err := s.Get(book, id)
	if err != nil {
		return nil, err
	}
	if err := s.apply(book, in, b); err != nil {
		return nil, err
	}
	b.Category = nil
	if err := s.repo.UpdateBill(b); err != nil {
		return nil, err
	}
	return s.Get(book, id)
}

func (s *BillService) Delete(book models.Book, id string) error {
	b, err := s.Get(book, id)
	if err != nil {
		return err
	}
	return s.repo.DeleteBill(b)
}

type PayInput struct {
	DueDate models.Date `json:"dueDate"` // the due date being paid, so two people cannot pay it twice
	Amount  float64     `json:"amount"`
	Date    models.Date `json:"date"`
	AssetID *string     `json:"assetId"`
}

// Pay records the bill as an expense and schedules the next one.
func (s *BillService) Pay(book models.Book, id string, in PayInput) (*models.Transaction, error) {
	already := fail(http.StatusConflict, "Tagihan ini sudah dibayar")
	b, err := s.Get(book, id)
	if err != nil {
		return nil, err
	}
	if !in.DueDate.Equal(b.NextDue.Time) {
		return nil, already
	}
	t := &models.Transaction{MemberID: book.UserID, FamilyID: book.FamilyID, CategoryID: b.CategoryID, Category: b.Category}
	if err := s.transactions.apply(book, TransactionInput{
		Title: b.Name, Amount: in.Amount, Type: "expense", CategoryID: b.CategoryID, AssetID: in.AssetID, Date: in.Date,
	}, t); err != nil {
		return nil, err
	}
	paid, err := s.repo.PayBill(b, t)
	if err != nil {
		return nil, err
	}
	if !paid {
		return nil, already
	}
	return s.transactions.Get(book, t.ID)
}
