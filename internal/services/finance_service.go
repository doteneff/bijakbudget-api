package services

import (
	"slices"
	"strings"
	"time"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
)

// walletTypes are the assets money is paid from. Their balance follows the transactions.
var walletTypes = []string{"cash", "bank", "ewallet"}

var assetTypes = []string{"cash", "bank", "ewallet", "investment", "property", "vehicle", "other"}

// FinanceService covers monthly budgets, summaries and assets.
type FinanceService struct {
	repo         *repositories.FinanceRepository
	transactions *repositories.TransactionRepository
}

func NewFinanceService(repo *repositories.FinanceRepository, transactions *repositories.TransactionRepository) *FinanceService {
	return &FinanceService{repo, transactions}
}

func (s *FinanceService) SetBudget(book models.Book, month string, amount float64) error {
	if _, err := time.Parse("2006-01", month); err != nil {
		return invalid("Bulan harus berformat YYYY-MM")
	}
	if !(amount >= 0 && amount <= maxAmount) {
		return invalid("Jumlah anggaran tidak valid")
	}
	return s.repo.SetBudget(book, month, amount)
}

// Summary reports the month containing day, and the position as of day.
func (s *FinanceService) Summary(book models.Book, day models.Date) (*models.Summary, error) {
	first := models.Date{Time: time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)}
	last := models.Date{Time: first.AddDate(0, 1, -1)}
	month := day.Format("2006-01")

	totals, err := s.transactions.Totals(book, first, last, day)
	if err != nil {
		return nil, err
	}
	categories, err := s.transactions.SpendingByCategory(book, first, last)
	if err != nil {
		return nil, err
	}
	entries, err := s.transactions.List(book, day, day)
	if err != nil {
		return nil, err
	}
	budget, err := s.repo.Budget(book, month)
	if err != nil {
		return nil, err
	}

	out := &models.Summary{
		Date: day, Month: month,
		DaySpent: totals.DaySpent, DayIncome: totals.DayIncome, SpentToDate: totals.SpentToDate,
		MonthSpent: totals.MonthSpent, MonthIncome: totals.MonthIncome,
		Categories: categories, Transactions: entries,
	}
	if budget != nil {
		leftAtDate, monthLeft := budget.Amount-totals.SpentToDate, budget.Amount-totals.MonthSpent
		out.Budget, out.LeftAtDate, out.MonthLeft = &budget.Amount, &leftAtDate, &monthLeft
		out.BudgetMonth = &budget.Month
	}
	return out, nil
}

type AssetInput struct {
	Name  string   `json:"name"`
	Type  string   `json:"type"`
	Value *float64 `json:"value"` // may be left out when editing, to keep the current balance
	Note  *string  `json:"note"`
}

func (in AssetInput) apply(a *models.Asset) error {
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 100 {
		return invalid("Nama aset wajib diisi")
	}
	if !slices.Contains(assetTypes, in.Type) {
		return invalid("Jenis aset tidak valid")
	}
	if in.Value != nil {
		if !(*in.Value >= 0 && *in.Value <= maxAmount) {
			return invalid("Nilai aset tidak valid")
		}
		a.Value = *in.Value
	}
	if in.Note != nil && len(*in.Note) > 1000 {
		return invalid("Catatan terlalu panjang")
	}
	a.Name, a.Type, a.Note = name, in.Type, in.Note
	return nil
}

// checkWallet makes sure the asset is in the book and can be paid from.
func checkWallet(repo *repositories.FinanceRepository, book models.Book, id string) error {
	a, err := repo.Asset(book, id)
	if err != nil || !slices.Contains(walletTypes, a.Type) {
		return invalid("Dompet tidak ditemukan")
	}
	return nil
}

func (s *FinanceService) Assets(book models.Book) ([]models.Asset, error) { return s.repo.Assets(book) }

func (s *FinanceService) CreateAsset(book models.Book, in AssetInput) (*models.Asset, error) {
	if in.Value == nil {
		return nil, invalid("Nilai aset wajib diisi")
	}
	a := &models.Asset{UserID: book.UserID, FamilyID: book.FamilyID}
	if err := in.apply(a); err != nil {
		return nil, err
	}
	return a, s.repo.CreateAsset(a)
}

func (s *FinanceService) UpdateAsset(book models.Book, id string, in AssetInput) (*models.Asset, error) {
	a, err := s.repo.Asset(book, id)
	if err != nil {
		return nil, notFound(err, "Aset")
	}
	if err := in.apply(a); err != nil {
		return nil, err
	}
	if err := s.repo.SaveAsset(a, in.Value != nil); err != nil {
		return nil, err
	}
	return s.repo.Asset(book, id)
}

func (s *FinanceService) DeleteAsset(book models.Book, id string) error {
	a, err := s.repo.Asset(book, id)
	if err != nil {
		return notFound(err, "Aset")
	}
	return s.repo.DeleteAsset(a)
}
