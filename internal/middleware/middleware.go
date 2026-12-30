package middleware

import (
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/doteneff/bijakbudget-api/internal/models"
	"github.com/doteneff/bijakbudget-api/internal/repositories"
	"github.com/doteneff/bijakbudget-api/internal/utils"
	"github.com/gin-gonic/gin"
)

const (
	userKey = "user"
	bookKey = "book"
)

// Auth requires a session token. The user is reloaded each time so that revoked tokens and
// removed family memberships take effect immediately.
func Auth(users *repositories.UserRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if found {
			if claims, err := utils.ParseToken(token, utils.PurposeSession); err == nil {
				if user, err := users.FindByID(claims.Subject); err == nil && user.TokenVersion == claims.Version {
					c.Set(userKey, user)
					c.Next()
					return
				}
			}
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Silakan masuk kembali"})
	}
}

// Book selects the personal or family ledger from ?scope=.
func Book() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := CurrentUser(c)
		book := models.Book{UserID: user.ID}
		switch c.DefaultQuery("scope", "personal") {
		case "personal":
		case "family":
			if user.FamilyID == nil {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Kamu belum tergabung dalam keluarga"})
				return
			}
			book.FamilyID = user.FamilyID
		default:
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "scope harus personal atau family"})
			return
		}
		c.Set(bookKey, book)
		c.Next()
	}
}

func CurrentUser(c *gin.Context) *models.User { return c.MustGet(userKey).(*models.User) }

func CurrentBook(c *gin.Context) models.Book { return c.MustGet(bookKey).(models.Book) }

// CORS allows the origins listed in CORS_ORIGINS (comma separated), for the web build.
func CORS() gin.HandlerFunc {
	allowed := strings.Split(os.Getenv("CORS_ORIGINS"), ",")
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" && slices.Contains(allowed, origin) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			// Without this, browsers repeat the permission request before nearly every call.
			c.Header("Access-Control-Max-Age", "7200")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
