package handlers

import (
	"net/http"
	"time"

	"github.com/doteneff/bijakbudget-api/internal/middleware"
	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/services"
	"github.com/doteneff/bijakbudget-api/internal/storage"
	"github.com/gin-gonic/gin"
)

// FinanceHandler serves everything that lives in a book.
type FinanceHandler struct {
	categories   *services.CategoryService
	transactions *services.TransactionService
	finance      *services.FinanceService
	bills        *services.BillService
	store        storage.Store
}

func NewFinanceHandler(c *services.CategoryService, t *services.TransactionService, f *services.FinanceService, b *services.BillService, store storage.Store) *FinanceHandler {
	return &FinanceHandler{c, t, f, b, store}
}

func (h *FinanceHandler) ListCategories(c *gin.Context) {
	list, err := h.categories.List(middleware.CurrentBook(c))
	reply(c, http.StatusOK, list, err)
}

func (h *FinanceHandler) CreateCategory(c *gin.Context) {
	var in services.CategoryInput
	if bind(c, &in) {
		res, err := h.categories.Create(middleware.CurrentBook(c), in)
		reply(c, http.StatusCreated, res, err)
	}
}

func (h *FinanceHandler) UpdateCategory(c *gin.Context) {
	var in services.CategoryInput
	if id, ok := idParam(c); ok && bind(c, &in) {
		res, err := h.categories.Update(middleware.CurrentBook(c), id, in)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *FinanceHandler) DeleteCategory(c *gin.Context) {
	if id, ok := idParam(c); ok {
		reply(c, http.StatusNoContent, nil, h.categories.Delete(middleware.CurrentBook(c), id))
	}
}

// ListTransactions takes ?from=&to=, both defaulting to the bounds of the current month.
func (h *FinanceHandler) ListTransactions(c *gin.Context) {
	now := time.Now()
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	from, errFrom := models.ParseDate(c.DefaultQuery("from", first.Format(models.DateLayout)))
	to, errTo := models.ParseDate(c.DefaultQuery("to", first.AddDate(0, 1, -1).Format(models.DateLayout)))
	if errFrom != nil || errTo != nil || to.Before(from.Time) || to.Sub(from.Time) > 366*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Rentang tanggal tidak valid (maks. 1 tahun)"})
		return
	}
	list, err := h.transactions.List(middleware.CurrentBook(c), from, to)
	reply(c, http.StatusOK, list, err)
}

func (h *FinanceHandler) GetTransaction(c *gin.Context) {
	if id, ok := idParam(c); ok {
		res, err := h.transactions.Get(middleware.CurrentBook(c), id)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *FinanceHandler) CreateTransaction(c *gin.Context) {
	var in services.TransactionInput
	if bind(c, &in) {
		res, err := h.transactions.Create(middleware.CurrentBook(c), in)
		reply(c, http.StatusCreated, res, err)
	}
}

func (h *FinanceHandler) UpdateTransaction(c *gin.Context) {
	var in services.TransactionInput
	if id, ok := idParam(c); ok && bind(c, &in) {
		res, err := h.transactions.Update(middleware.CurrentBook(c), id, in)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *FinanceHandler) DeleteTransaction(c *gin.Context) {
	if id, ok := idParam(c); ok {
		t, err := h.transactions.Delete(middleware.CurrentBook(c), id)
		if err == nil && t.Receipt != nil {
			removeImage(c, h.store, *t.Receipt)
		}
		reply(c, http.StatusNoContent, nil, err)
	}
}

func (h *FinanceHandler) GetReceipt(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	t, err := h.transactions.Get(middleware.CurrentBook(c), id)
	if err != nil {
		reply(c, http.StatusOK, nil, err)
		return
	}
	if t.Receipt == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transaksi ini tidak punya foto"})
		return
	}
	serveImage(c, h.store, *t.Receipt, "private, no-store")
}

func (h *FinanceHandler) UploadReceipt(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	// Checked before storing, so strangers cannot fill the storage.
	if _, err := h.transactions.Get(middleware.CurrentBook(c), id); err != nil {
		reply(c, http.StatusOK, nil, err)
		return
	}
	if key, ok := storeImage(c, h.store, "receipt", "receipts", 5); ok {
		h.setReceipt(c, id, &key)
	}
}

func (h *FinanceHandler) DeleteReceipt(c *gin.Context) {
	if id, ok := idParam(c); ok {
		h.setReceipt(c, id, nil)
	}
}

func (h *FinanceHandler) setReceipt(c *gin.Context, id string, key *string) {
	t, old, err := h.transactions.SetReceipt(middleware.CurrentBook(c), id, key)
	if err != nil && key != nil {
		removeImage(c, h.store, *key)
	}
	if err == nil && old != nil {
		removeImage(c, h.store, *old)
	}
	reply(c, http.StatusOK, t, err)
}

// Summary takes ?date=; the app always sends the user's local date.
func (h *FinanceHandler) Summary(c *gin.Context) {
	day, err := models.ParseDate(c.DefaultQuery("date", time.Now().Format(models.DateLayout)))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tanggal harus berformat YYYY-MM-DD"})
		return
	}
	res, err := h.finance.Summary(middleware.CurrentBook(c), day)
	reply(c, http.StatusOK, res, err)
}

func (h *FinanceHandler) SetBudget(c *gin.Context) {
	var in struct {
		Amount *float64 `json:"amount" binding:"required"`
	}
	if bind(c, &in) {
		err := h.finance.SetBudget(middleware.CurrentBook(c), c.Param("month"), *in.Amount)
		reply(c, http.StatusNoContent, nil, err)
	}
}

func (h *FinanceHandler) ListAssets(c *gin.Context) {
	list, err := h.finance.Assets(middleware.CurrentBook(c))
	reply(c, http.StatusOK, list, err)
}

func (h *FinanceHandler) CreateAsset(c *gin.Context) {
	var in services.AssetInput
	if bind(c, &in) {
		res, err := h.finance.CreateAsset(middleware.CurrentBook(c), in)
		reply(c, http.StatusCreated, res, err)
	}
}

func (h *FinanceHandler) UpdateAsset(c *gin.Context) {
	var in services.AssetInput
	if id, ok := idParam(c); ok && bind(c, &in) {
		res, err := h.finance.UpdateAsset(middleware.CurrentBook(c), id, in)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *FinanceHandler) DeleteAsset(c *gin.Context) {
	if id, ok := idParam(c); ok {
		reply(c, http.StatusNoContent, nil, h.finance.DeleteAsset(middleware.CurrentBook(c), id))
	}
}

func (h *FinanceHandler) ListBills(c *gin.Context) {
	list, err := h.bills.List(middleware.CurrentBook(c))
	reply(c, http.StatusOK, list, err)
}

func (h *FinanceHandler) CreateBill(c *gin.Context) {
	var in services.BillInput
	if bind(c, &in) {
		res, err := h.bills.Create(middleware.CurrentBook(c), in)
		reply(c, http.StatusCreated, res, err)
	}
}

func (h *FinanceHandler) UpdateBill(c *gin.Context) {
	var in services.BillInput
	if id, ok := idParam(c); ok && bind(c, &in) {
		res, err := h.bills.Update(middleware.CurrentBook(c), id, in)
		reply(c, http.StatusOK, res, err)
	}
}

func (h *FinanceHandler) DeleteBill(c *gin.Context) {
	if id, ok := idParam(c); ok {
		reply(c, http.StatusNoContent, nil, h.bills.Delete(middleware.CurrentBook(c), id))
	}
}

func (h *FinanceHandler) PayBill(c *gin.Context) {
	var in services.PayInput
	if id, ok := idParam(c); ok && bind(c, &in) {
		res, err := h.bills.Pay(middleware.CurrentBook(c), id, in)
		reply(c, http.StatusCreated, res, err)
	}
}
