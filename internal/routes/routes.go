package routes

import (
	"log"

	"github.com/doteneff/bijakbudget-api/internal/handlers"
	"github.com/doteneff/bijakbudget-api/internal/middleware"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
	"github.com/doteneff/bijakbudget-api/internal/services"
	"github.com/doteneff/bijakbudget-api/internal/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(r *gin.Engine, db *gorm.DB) {
	store, err := storage.FromEnv()
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repositories.NewUserRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)
	financeRepo := repositories.NewFinanceRepository(db)

	authService := services.NewAuthService(userRepo)

	auth := handlers.NewAuthHandler(authService)
	account := handlers.NewAccountHandler(
		services.NewAccountService(userRepo, authService), services.NewFamilyService(userRepo), store)
	transactions := services.NewTransactionService(transactionRepo, categoryRepo, financeRepo)
	finance := handlers.NewFinanceHandler(
		services.NewCategoryService(categoryRepo),
		transactions,
		services.NewFinanceService(financeRepo, transactionRepo),
		services.NewBillService(financeRepo, categoryRepo, transactions), store)

	r.Use(middleware.CORS())
	r.GET("/uploads/avatars/:name", account.ServeAvatar)

	api := r.Group("/api/v1")

	public := api.Group("/auth")
	public.POST("/register/code", auth.RequestRegisterCode)
	public.POST("/register", auth.Register)
	public.POST("/login", auth.Login)
	public.POST("/google", auth.Google)
	public.POST("/firebase", auth.Firebase)
	public.POST("/otp/request", auth.RequestCode)
	public.POST("/password/reset", auth.ResetPassword)
	public.POST("/2fa/verify", auth.VerifyMFA)

	private := api.Group("", middleware.Auth(userRepo))
	private.GET("/me", account.Me)
	private.PUT("/me", account.UpdateProfile)
	private.POST("/me/avatar", account.UploadAvatar)
	private.DELETE("/me/avatar", account.DeleteAvatar)
	private.PUT("/me/password", account.SetPassword)
	private.POST("/me/2fa/setup", account.SetupTOTP)
	private.POST("/me/2fa/enable", account.EnableTOTP)
	private.POST("/me/2fa/disable", account.DisableTOTP)

	private.GET("/family", account.Family)
	private.POST("/family", account.CreateFamily)
	private.POST("/family/join", account.JoinFamily)
	private.POST("/family/leave", account.LeaveFamily)
	private.POST("/family/invite-code", account.RotateInviteCode)
	private.DELETE("/family/members/:id", account.RemoveMember)

	book := private.Group("", middleware.Book())
	book.GET("/categories", finance.ListCategories)
	book.POST("/categories", finance.CreateCategory)
	book.PUT("/categories/:id", finance.UpdateCategory)
	book.DELETE("/categories/:id", finance.DeleteCategory)
	book.GET("/transactions", finance.ListTransactions)
	book.POST("/transactions", finance.CreateTransaction)
	book.GET("/transactions/:id", finance.GetTransaction)
	book.PUT("/transactions/:id", finance.UpdateTransaction)
	book.DELETE("/transactions/:id", finance.DeleteTransaction)
	book.GET("/transactions/:id/receipt", finance.GetReceipt)
	book.POST("/transactions/:id/receipt", finance.UploadReceipt)
	book.DELETE("/transactions/:id/receipt", finance.DeleteReceipt)
	book.GET("/summary", finance.Summary)
	book.PUT("/budgets/:month", finance.SetBudget)
	book.GET("/assets", finance.ListAssets)
	book.POST("/assets", finance.CreateAsset)
	book.PUT("/assets/:id", finance.UpdateAsset)
	book.DELETE("/assets/:id", finance.DeleteAsset)
	book.GET("/bills", finance.ListBills)
	book.POST("/bills", finance.CreateBill)
	book.PUT("/bills/:id", finance.UpdateBill)
	book.DELETE("/bills/:id", finance.DeleteBill)
	book.POST("/bills/:id/pay", finance.PayBill)
}
